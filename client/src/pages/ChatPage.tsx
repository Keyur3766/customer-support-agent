import { useState } from 'react'
import { Navbar } from '../components/Navbar'
import { ChatWindow } from '../components/chat/ChatWindow'
import { Sidebar } from '../components/chat/Sidebar'
import type { DocumentEntry } from '../components/chat/types'
import { apiPost, apiUpload, ApiError } from '../lib/api'
import type { ChatMessage, Chunk, Document, LLMAnswer } from '../types'

let idCounter = 0
function nextId(): string {
  idCounter += 1
  return `${Date.now()}-${idCounter}`
}

export function ChatPage() {
  const [documents, setDocuments] = useState<DocumentEntry[]>([])
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [pending, setPending] = useState(false)

  const hasReadyDocument = documents.some((d) => d.status === 'ready')

  async function handleUpload(file: File) {
    const placeholderId = nextId()
    setDocuments((docs) => [
      ...docs,
      {
        id: placeholderId,
        user_id: 0,
        filename: file.name,
        created_at: new Date().toISOString(),
        status: 'uploading',
      },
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
    setMessages((msgs) => [...msgs, { id: nextId(), role: 'user', content: question }])
    setPending(true)

    try {
      const answer = await apiPost<LLMAnswer>('/ask', { question })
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
        <Sidebar documents={documents} onUpload={handleUpload} />
        <ChatWindow
          messages={messages}
          onSend={handleSend}
          disabled={!hasReadyDocument}
          disabledHint="Upload a document to start asking questions"
          pending={pending}
        />
      </div>
    </div>
  )
}
