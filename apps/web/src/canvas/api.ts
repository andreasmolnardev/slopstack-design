import type { CanvasRevision, DesignCanvasDocument, DesignProject, DesignProposal, DesignQuestion, DesignReview, DesignSession, WorkspaceSettings } from './types'

const path = (id: string) => encodeURIComponent(id)
async function request<T>(token: string, url: string, method = 'GET', body?: unknown): Promise<T> {
  const response = await fetch(`/api/design${url}`, { method, headers: { Authorization: `Bearer ${token}`, ...(body === undefined ? {} : { 'Content-Type': 'application/json' }) }, ...(body === undefined ? {} : { body: JSON.stringify(body) }) })
  if (!response.ok) { let message = `Request failed (${response.status})`; try { const data = await response.json(); message = data.message || message } catch { /* response was not JSON */ } throw new Error(message) }
  if (response.status === 204) return undefined as T
  return response.json() as Promise<T>
}
type Row = Record<string, unknown>
const jsonValue = <T>(value: unknown, fallback: T): T => { if (typeof value !== 'string') return (value ?? fallback) as T; try { return JSON.parse(value) as T } catch { return fallback } }
const normalizeCanvas = (row: Row): DesignCanvasDocument => ({ ...row, viewport: jsonValue(row.viewport ?? row.viewport_json, { x: 0, y: 0, zoom: 1 }), frames: jsonValue(row.frames ?? row.frames_json, []), revision: Number(row.revision) } as unknown as DesignCanvasDocument)
const question = (row: Row): DesignQuestion => ({ ...row, options: jsonValue(row.options ?? row.options_json, []) } as unknown as DesignQuestion)
const revision = (row: Row): CanvasRevision => ({ ...row, frames: jsonValue(row.frames ?? row.frames_json, []), revision: Number(row.revision) } as unknown as CanvasRevision)
export const canvasApi = {
  listProjects: (token: string) => request<DesignProject[]>(token, '/projects'),
  createProject: (token: string, input: Pick<DesignProject, 'name'> & Partial<Pick<DesignProject, 'repository_url' | 'metadata'>>) => request<{ id: string }>(token, '/projects', 'POST', input),
  listSessions: (token: string, project: string) => request<DesignSession[]>(token, `/projects/${path(project)}/sessions`),
  getSession: (token: string, session: string) => request<DesignSession>(token, `/sessions/${path(session)}`),
  createSession: (token: string, project: string, input: { title: string; context?: Record<string, unknown> }) => request<{ id: string }>(token, `/projects/${path(project)}/sessions`, 'POST', input),
  listCanvases: (token: string, session: string) => request<Row[]>(token, `/sessions/${path(session)}/canvases`).then(rows => rows.map(normalizeCanvas)),
  createCanvas: (token: string, session: string, input: Partial<DesignCanvasDocument>) => request<Row>(token, `/sessions/${path(session)}/canvases`, 'POST', input).then(normalizeCanvas),
  getCanvas: (token: string, canvas: string) => request<Row>(token, `/canvases/${path(canvas)}`).then(row => normalizeCanvas(row)),
  saveCanvas: (token: string, canvas: string, input: Partial<DesignCanvasDocument>) => request<Row>(token, `/canvases/${path(canvas)}`, 'PUT', input).then(normalizeCanvas),
  listRevisions: (token: string, canvas: string) => request<Row[]>(token, `/canvases/${path(canvas)}/revisions`).then(rows => rows.map(revision)),
  restoreRevision: (token: string, canvas: string, revision: string) => request<Row>(token, `/canvases/${path(canvas)}/restore/${path(revision)}`, 'POST').then(normalizeCanvas),
  listQuestions: (token: string, session: string) => request<Row[]>(token, `/sessions/${path(session)}/questions`).then(rows => rows.map(question)),
  createQuestion: (token: string, session: string, input: { prompt: string; options: string[]; canvas?: string }) => request<{ id: string }>(token, `/sessions/${path(session)}/questions`, 'POST', input),
  answerQuestion: (token: string, question: string, input: { selected_option: string; answer_text: string }) => request<{ id: string; status: DesignQuestion['status'] }>(token, `/questions/${path(question)}/answer`, 'POST', input),
  listProposals: (token: string, session: string) => request<DesignProposal[]>(token, `/sessions/${path(session)}/proposals`),
  listReviews: (token: string, proposal: string) => request<DesignReview[]>(token, `/proposals/${path(proposal)}/reviews`),
  createReview: (token: string, proposal: string, input: { decision: DesignReview['decision']; feedback: string }) => request<DesignReview>(token, `/proposals/${path(proposal)}/reviews`, 'POST', input),
  getSettings: (token: string) => request<WorkspaceSettings>(token, '/settings'),
  saveSettings: (token: string, input: WorkspaceSettings) => request<WorkspaceSettings>(token, '/settings', 'PUT', input),
  getMcpConfig: (token: string) => request<Record<string, unknown>>(token, '/mcp-config'),
}
