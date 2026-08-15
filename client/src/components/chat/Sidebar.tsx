import { useRef } from 'react'
import type { ChangeEvent } from 'react'
import type { DocumentEntry } from './types'

interface SidebarProps {
  documents: DocumentEntry[]
  selectedDocumentId: string | null
  onUpload: (file: File) => void
  onSelectDocument: (documentId: string) => void
}

const STATUS_LABEL: Record<DocumentEntry['status'], string> = {
  uploading: 'Uploading…',
  indexing: 'Indexing…',
  ready: 'Ready',
  error: 'Failed',
}

export function Sidebar({ documents, selectedDocumentId, onUpload, onSelectDocument }: SidebarProps) {
  const fileInputRef = useRef<HTMLInputElement>(null)

  function handleFileChange(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    if (file) onUpload(file)
    e.target.value = ''
  }

  return (
    <aside className="sidebar">
      <button
        type="button"
        className="btn-upload"
        onClick={() => fileInputRef.current?.click()}
      >
        + Upload document
      </button>
      <input
        ref={fileInputRef}
        type="file"
        accept=".pdf,.txt,.docx"
        hidden
        onChange={handleFileChange}
      />

      <div className="doc-list">
        <p className="doc-list-heading">Knowledge base</p>
        {documents.length === 0 && (
          <p className="doc-list-empty">No documents yet. Upload a PDF, TXT, or DOCX to get started.</p>
        )}
        {documents.map((doc) => (
          <div
            key={doc.id}
            className={`doc-item${doc.id === selectedDocumentId ? ' doc-item--selected' : ''}`}
            data-status={doc.status}
            role="button"
            tabIndex={doc.status === 'ready' ? 0 : -1}
            aria-disabled={doc.status !== 'ready'}
            onClick={() => doc.status === 'ready' && onSelectDocument(doc.id)}
          >
            <span className="doc-name" title={doc.filename}>
              {doc.filename}
            </span>
            <span className={`doc-status doc-status--${doc.status}`}>
              {STATUS_LABEL[doc.status]}
            </span>
          </div>
        ))}
      </div>
    </aside>
  )
}
