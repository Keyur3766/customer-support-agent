import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { useDelayedFlag } from '../../lib/useDelayedFlag'
import type { ChatMessage } from '../../types'

interface ChatWindowProps {
  messages: ChatMessage[]
  onSend: (question: string) => void
  disabled: boolean
  disabledHint: string
  pending: boolean
}

export function ChatWindow({ messages, onSend, disabled, disabledHint, pending }: ChatWindowProps) {
  const [input, setInput] = useState('')
  const endRef = useRef<HTMLDivElement>(null)
  const showSlowHint = useDelayedFlag(pending, 6000)

  useEffect(() => {
    endRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, pending])

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    const question = input.trim()
    if (!question || disabled || pending) return
    onSend(question)
    setInput('')
  }

  return (
    <div className="chat-window">
      <div className="chat-messages">
        {messages.length === 0 && (
          <div className="chat-empty">
            <h2>Ask anything about your documents</h2>
            <p>{disabled ? disabledHint : 'Upload a document, then ask a question about it.'}</p>
          </div>
        )}

        {messages.map((m) => (
          <div key={m.id} className={`bubble bubble--${m.role}`}>
            <p>{m.content}</p>
          </div>
        ))}

        {pending && (
          <div className="bubble bubble--assistant bubble--pending">
            <div className="pending-dots">
              <span className="typing-dot" />
              <span className="typing-dot" />
              <span className="typing-dot" />
            </div>
            {showSlowHint && (
              <p className="pending-hint">
                Still working — the server may be waking up from idle, this can take up to a minute.
              </p>
            )}
          </div>
        )}

        <div ref={endRef} />
      </div>

      <form className="chat-composer" onSubmit={handleSubmit}>
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder={disabled ? disabledHint : 'Ask a question about your documents…'}
          disabled={disabled}
        />
        <button type="submit" disabled={disabled || pending || !input.trim()}>
          Send
        </button>
      </form>
    </div>
  )
}
