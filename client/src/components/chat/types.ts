import type { Document } from '../../types'

export interface DocumentEntry extends Document {
  status: 'uploading' | 'indexing' | 'ready' | 'error'
}
