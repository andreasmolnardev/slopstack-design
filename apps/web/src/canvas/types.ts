export interface DesignElementLayer { id: string; type: 'element'; tag: string; attributes: Record<string, string>; children: string[] }
export interface DesignTextLayer { id: string; type: 'text'; text: string }
export type DesignLayer = DesignElementLayer | DesignTextLayer
export interface DesignLayerTree { roots: string[]; nodes: DesignLayer[] }
export interface DesignFrame { id: string; title: string; x: number; y: number; width: number; height: number; style: string; tree: DesignLayerTree }
export interface DesignViewport { x: number; y: number; zoom: number }
export interface DesignCanvasDocument { id: string; session: string; proposal?: string; title: string; variant_label: string; viewport: DesignViewport; frames: DesignFrame[]; revision: number; status: 'draft' | 'review' | 'revision' | 'approved' | 'implemented'; created: string; updated: string }
export interface CanvasRevision { id: string; canvas: string; actor_type: 'agent' | 'user'; actor_id: string; summary: string; frames: DesignFrame[]; revision: number; created: string }
export interface DesignQuestion { id: string; session: string; canvas?: string; prompt: string; options: string[]; selected_option: string; answer_text: string; status: 'open' | 'answered' | 'dismissed'; created: string; updated: string }
export interface DesignProject { id: string; name: string; repository_url: string; metadata: Record<string, unknown> | string; created: string; updated: string }
export interface DesignSession { id: string; project: string; title: string; status: string; context: Record<string, unknown> | string; created: string; updated: string }
export interface DesignProposal { id: string; session?: string; title: string; description: string; preview_url: string; screenshot: string; revision: number; revision_of: string; created: string; updated: string }
export interface DesignReview { id: string; proposal?: string; reviewer?: string; decision: 'feedback' | 'approved' | 'rejected'; feedback: string; created: string }
export interface WorkspaceSettings { [key: string]: unknown }
