import type { ThemeMode } from '../../../types/common'

export interface ThemeOption {
  id: ThemeMode
  name: string
  tagline: string
  bg: string
  card: string
  border: string
  accent: string
  text: string
}

export interface WallpaperPreset {
  id: string
  name: string
  preview: string
}
