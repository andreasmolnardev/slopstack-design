import { useState } from 'react'
import { ChevronDown, ChevronRight, Copy, Plus, Trash2 } from 'lucide-react'
import type { DesignFrame, DesignLayerTree } from '../../canvas/types'
import { findLayer } from '../../canvas/layerOps'

export interface Selection { frameId: string; layerId?: string }
interface Props { frames: DesignFrame[]; selection: Selection | null; onSelect: (selection: Selection) => void; onAddFrame: () => void; onAddLayer: (type: 'element' | 'text') => void; onDuplicate: () => void; onDelete: () => void }
export function LayersPanel({ frames, selection, onSelect, onAddFrame, onAddLayer, onDuplicate, onDelete }: Props) {
  const [collapsed, setCollapsed] = useState<Set<string>>(new Set())
  const toggle = (key: string) => setCollapsed(current => { const next = new Set(current); next.has(key) ? next.delete(key) : next.add(key); return next })
  const renderLayer = (tree: DesignLayerTree, frameId: string, key: string, depth: number, ancestors: Set<string>): React.ReactNode => {
    const node = findLayer(tree, key); if (!node || ancestors.has(key)) return null
    const children = node.type === 'element' ? node.children : []; const next = new Set(ancestors).add(key); const closed = collapsed.has(key)
    return <div key={key}><div className="sd-layer-row" style={{ display: 'flex', paddingLeft: depth * 14 }}><button type="button" aria-label={closed ? 'Expand layer' : 'Collapse layer'} onClick={() => toggle(key)} disabled={!children.length}>{children.length ? closed ? <ChevronRight size={14}/> : <ChevronDown size={14}/> : '·'}</button><button type="button" className={selection?.layerId === key && selection.frameId === frameId ? 'sd-selected' : ''} onClick={() => onSelect({ frameId, layerId: key })}>{node.type === 'text' ? node.text || 'Text' : node.tag}</button></div>{!closed && children.map(child => renderLayer(tree, frameId, child, depth + 1, next))}</div>
  }
  return <aside className="sd-layers-panel"><div className="sd-panel-heading"><strong>Layers</strong> <button type="button" onClick={onAddFrame}><Plus size={14}/> Frame</button></div><div className="sd-layer-actions"><button type="button" onClick={() => onAddLayer('element')} disabled={!selection}>+ Box</button><button type="button" onClick={() => onAddLayer('text')} disabled={!selection}>+ Text</button><button type="button" aria-label="Duplicate selection" onClick={onDuplicate} disabled={!selection}><Copy size={14}/></button><button type="button" aria-label="Delete selection" onClick={onDelete} disabled={!selection}><Trash2 size={14}/></button></div>{frames.map(frame => <div key={frame.id}><div className="sd-layer-row"><button type="button" aria-label={collapsed.has(frame.id) ? 'Expand frame' : 'Collapse frame'} onClick={() => toggle(frame.id)}>{collapsed.has(frame.id) ? <ChevronRight size={14}/> : <ChevronDown size={14}/>}</button><button type="button" className={selection?.frameId === frame.id && !selection.layerId ? 'sd-selected' : ''} onClick={() => onSelect({ frameId: frame.id })}>{frame.title}</button></div>{!collapsed.has(frame.id) && frame.tree.roots.map(key => renderLayer(frame.tree, frame.id, key, 1, new Set()))}</div>)}</aside>
}
