import { useEffect, useState } from 'react'
import { Navbar } from '../components/Navbar'
import { ChatWindow } from '../components/chat/ChatWindow'
import { Sidebar } from '../components/chat/Sidebar'
import type { DocumentEntry } from '../components/chat/types'
import { useAuth } from '../context/AuthContext'
import { apiGet, apiPost, apiUpload, ApiError } from '../lib/api'
import type { ChatMessage, Chunk, Document, LLMAnswer, Message } from '../types'

let idCounter = 0
function nextId(): string {
  idCounter += 1
  return `${Date.now()}-${idCounter}`
}

export function ChatPage() {
  const { token } = useAuth()
  const [documents, setDocuments] = useState<DocumentEntry[]>([])
  const [selectedDocumentId, setSelectedDocumentId] = useState<string | null>(null)
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [pending, setPending] = useState(false)

  const selectedDocument = documents.find((d) => d.id === selectedDocumentId)
  const canAsk = selectedDocument?.status === 'ready'

  const disabledHint =
    documents.length === 0
      ? 'Upload a document to start asking questions'
      : !selectedDocumentId
        ? 'Select a document to start asking questions'
        : 'Wait for the document to finish indexing'

  // Keyed on the token so a session change — logging out, or an expired
  // token silently recovering into a fresh guest session — clears out the
  // previous session's documents and chat instead of leaving them on
  // screen until the user manually refreshes.
  useEffect(() => {
    setDocuments([])
    setSelectedDocumentId(null)
    setMessages([])

    if (!token) return

    apiGet<Document[]>('/documents')
      .then((docs) => {
        setDocuments(docs.map((doc) => ({ ...doc, status: 'ready' })))
        if (docs.length > 0) {
          setSelectedDocumentId(docs[0].id)
        }
      })
      .catch((err) => {
        console.error('Failed to load documents', err)
        const message = err instanceof ApiError ? err.message : 'Something went wrong'
        setMessages((msgs) => [
          ...msgs,
          { id: nextId(), role: 'assistant', content: `Couldn't load your documents: ${message}` },
        ])
      })
  }, [token])

  useEffect(() => {
    if (!selectedDocumentId) {
      setMessages([])
      return
    }

    apiGet<Message[]>(`/documents/${selectedDocumentId}/messages`)
      .then((history) => {
        setMessages(
          history.map((m) => ({
            id: m.id,
            role: m.role,
            content: m.content,
            source: m.source || undefined,
          })),
        )
      })
      .catch((err) => {
        console.error('Failed to load conversation', err)
        const message = err instanceof ApiError ? err.message : 'Something went wrong'
        setMessages((msgs) => [
          ...msgs,
          { id: nextId(), role: 'assistant', content: `Couldn't load conversation history: ${message}` },
        ])
      })
  }, [selectedDocumentId])

  async function handleUpload(file: File) {
    const placeholderId = nextId()
    setDocuments((docs) => [
      {
        id: placeholderId,
        user_id: 0,
        filename: file.name,
        created_at: new Date().toISOString(),
        status: 'uploading',
      },
      ...docs,
    ])

    try {
      const form = new FormData()
      form.append('file', file)
      const doc = await apiUpload<Document>('/documents', form)

      setDocuments((docs) =>
        docs.map((d) => (d.id === placeholderId ? { ...doc, status: 'indexing' } : d)),
      )

      await apiPost<Chunk[]>(`/documents/${doc.id}/embeddings`, {})

      setDocuments((docs) => docs.map((d) => (d.id === doc.id ? { ...d, status: 'ready' } : d)))
      setSelectedDocumentId(doc.id)
    } catch (err) {
      const message = err instanceof ApiError ? err.message : 'Upload failed'
      setDocuments((docs) =>
        docs.map((d) => (d.id === placeholderId ? { ...d, status: 'error' } : d)),
      )
      setMessages((msgs) => [
        ...msgs,
        { id: nextId(), role: 'assistant', content: `Couldn't process "${file.name}": ${message}` },
      ])
    }
  }

  async function handleSend(question: string) {
    if (!selectedDocumentId) return

    setMessages((msgs) => [...msgs, { id: nextId(), role: 'user', content: question }])
    setPending(true)

    try {
      const answer = await apiPost<LLMAnswer>(`/documents/${selectedDocumentId}/ask`, { question })
      setMessages((msgs) => [
        ...msgs,
        { id: nextId(), role: 'assistant', content: answer.answer, source: answer.source },
      ])
    } catch (err) {
      const message = err instanceof ApiError ? err.message : 'Something went wrong'
      setMessages((msgs) => [...msgs, { id: nextId(), role: 'assistant', content: message }])
    } finally {
      setPending(false)
    }
  }

  return (
    <div className="page">
      <Navbar />
      <div className="app-shell">
        <Sidebar
          documents={documents}
          selectedDocumentId={selectedDocumentId}
          onUpload={handleUpload}
          onSelectDocument={setSelectedDocumentId}
        />
        <ChatWindow
          messages={messages}
          onSend={handleSend}
          disabled={!canAsk}
          disabledHint={disabledHint}
          pending={pending}
        />
      </div>
    </div>
  )
}
