import type { DesignFrame, DesignLayer, DesignLayerTree } from './types'

const id = () => crypto.randomUUID()
export function parseInlineStyle(style: string): Record<string, string> {
  return Object.fromEntries(style.split(';').map(part => { const i = part.indexOf(':'); return i < 0 ? ['', ''] : [part.slice(0, i).trim(), part.slice(i + 1).trim()] }).filter(([key]) => key))
}
export function serializeInlineStyle(style: Record<string, string>): string { return Object.entries(style).filter(([, value]) => value.trim()).map(([key, value]) => `${key}: ${value}`).join('; ') }
export function findLayer(tree: DesignLayerTree, layerId: string): DesignLayer | undefined { return tree.nodes.find(node => node.id === layerId) }
export function updateLayerStyle(tree: DesignLayerTree, layerId: string, changes: Record<string, string>): DesignLayerTree {
  return { ...tree, nodes: tree.nodes.map(node => node.id === layerId && node.type === 'element' ? { ...node, attributes: { ...node.attributes, style: serializeInlineStyle({ ...parseInlineStyle(node.attributes.style || ''), ...changes }) } } : node) }
}
export function updateLayerText(tree: DesignLayerTree, layerId: string, text: string): DesignLayerTree { return { ...tree, nodes: tree.nodes.map(node => node.id === layerId && node.type === 'text' ? { ...node, text } : node) } }
export function addChildElement(tree: DesignLayerTree, parentId: string | null, layer: DesignLayer): DesignLayerTree {
  const parent = parentId ? findLayer(tree, parentId) : undefined
  return { roots: parent?.type === 'element' ? tree.roots : [...tree.roots, layer.id], nodes: [...tree.nodes.map(node => node.id === parentId && node.type === 'element' ? { ...node, children: [...node.children, layer.id] } : node), layer] }
}
export function deleteLayer(tree: DesignLayerTree, layerId: string): DesignLayerTree {
  const removed = new Set<string>(); const visit = (key: string) => { if (removed.has(key)) return; removed.add(key); const node = findLayer(tree, key); if (node?.type === 'element') node.children.forEach(visit) }; visit(layerId)
  return { roots: tree.roots.filter(key => !removed.has(key)), nodes: tree.nodes.filter(node => !removed.has(node.id)).map(node => node.type === 'element' ? { ...node, children: node.children.filter(key => !removed.has(key)) } : node) }
}
export function duplicateLayer(tree: DesignLayerTree, layerId: string): DesignLayerTree {
  const copies: DesignLayer[] = []; const seen = new Set<string>(); const copy = (key: string): string | null => { const node = findLayer(tree, key); if (!node || seen.has(key)) return null; seen.add(key); const newId = id(); if (node.type === 'text') copies.push({ ...node, id: newId }); else { const children = node.children.map(copy).filter((child): child is string => child !== null); copies.push({ ...node, id: newId, attributes: { ...node.attributes }, children }) } return newId }; const root = copy(layerId); if (!root) return tree
  let inserted = false; const nodes = tree.nodes.map(node => { if (!inserted && node.type === 'element' && node.children.includes(layerId)) { inserted = true; const children = [...node.children]; children.splice(children.indexOf(layerId) + 1, 0, root); return { ...node, children } } return node }); const roots = [...tree.roots]; if (!inserted && roots.includes(layerId)) roots.splice(roots.indexOf(layerId) + 1, 0, root); else if (!inserted) return tree
  return { roots, nodes: [...nodes, ...copies] }
}
export function createStarterFrame(kind: 'desktop' | 'mobile' | 'card', x: number, y: number): DesignFrame {
  const nodes: DesignLayer[] = []; const text = (value: string) => { const key = id(); nodes.push({ id: key, type: 'text', text: value }); return key }; const el = (tag: string, style: string, children: string[]) => { const key = id(); nodes.push({ id: key, type: 'element', tag, attributes: { style }, children }); return key }
  const heading = el('div', 'font-size: 20px; font-weight: 600; color: #202823', [text('Taskboard')]); const subtitle = el('div', 'font-size: 13px; color: #69736c', [text('Your work at a glance')]); const header = el('div', 'display: flex; flex-direction: column; gap: 6px', [heading, subtitle]); const rows = ['Review project brief', 'Prepare first concepts', 'Share with the team'].map((label, index) => el('div', 'display: flex; justify-content: space-between; padding: 14px; border: 1px solid #e2e8e2; border-radius: 6px; font-size: 13px; color: #334039', [text(label), el('span', 'color: #758479; font-size: 12px', [text(index === 0 ? 'In progress' : 'To do')])])); const root = el('div', 'display: flex; flex-direction: column; gap: 16px; padding: 24px; background-color: #ffffff; font-family: sans-serif', [header, ...rows]); return { id: id(), title: kind === 'desktop' ? 'Desktop' : kind === 'mobile' ? 'Mobile' : 'Card', x, y, width: kind === 'desktop' ? 960 : kind === 'mobile' ? 375 : 420, height: kind === 'desktop' ? 640 : kind === 'mobile' ? 720 : 360, style: 'background-color: #ffffff', tree: { roots: [root], nodes } }
}
