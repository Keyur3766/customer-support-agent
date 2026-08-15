export interface User {
  id: number
  name: string
  email: string
}

export interface LoginResponse {
  token: string
}

export interface Document {
  id: string
  user_id: number
  filename: string
  created_at: string
}

export interface Chunk {
  id: string
  document_id: string
  index: number
  content: string
  embedding: number[]
}

export interface LLMAnswer {
  answer: string
  source: string
}

export interface Message {
  id: string
  document_id: string
  user_id: number
  role: 'user' | 'assistant'
  content: string
  source?: string
  created_at: string
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  source?: string
}
