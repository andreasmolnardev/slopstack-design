import { useEffect, useState } from 'react';
import type { DesignProject, DesignSession } from '../canvas/types';

type Props = { token: string; onOpen: (project: DesignProject, session: DesignSession) => void };
export default function HomeScreen({ token, onOpen }: Props) {
  const [projects, setProjects] = useState<DesignProject[]>([]);
  const [sessions, setSessions] = useState<Record<string, DesignSession[]>>({});
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const headers = { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' };
  async function request(path: string, init?: RequestInit) {
    const response = await fetch(path, { ...init, headers });
    if (!response.ok) throw new Error(`Request failed (${response.status})`);
    return response.json();
  }
  async function load() {
    try {
      const rows: DesignProject[] = await request('/api/design/projects');
      setProjects(rows);
      const results = await Promise.all(rows.map(async p => [p.id, await request(`/api/design/projects/${encodeURIComponent(p.id)}/sessions`)] as const));
      setSessions(Object.fromEntries(results)); setError('');
    } catch (e) { setError(e instanceof Error ? e.message : 'Could not load projects'); }
    finally { setLoading(false); }
  }
  useEffect(() => { void load(); }, [token]);
  async function createProject(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault(); const form = e.currentTarget; const data = new FormData(form);
    try { await request('/api/design/projects', { method: 'POST', body: JSON.stringify({ name: data.get('name'), repository_url: data.get('repository_url'), metadata: { design_system_notes: data.get('notes') } }) }); form.reset(); await load(); }
    catch (e) { setError(e instanceof Error ? e.message : 'Could not create project'); }
  }
  async function createSession(e: React.FormEvent<HTMLFormElement>, project: DesignProject) {
    e.preventDefault(); const form = e.currentTarget; const data = new FormData(form);
    try { const created = await request(`/api/design/projects/${encodeURIComponent(project.id)}/sessions`, { method: 'POST', body: JSON.stringify({ title: data.get('title'), context: {} }) }); const session: DesignSession = await request(`/api/design/sessions/${encodeURIComponent(created.id)}`); form.reset(); await load(); onOpen(project, session); }
    catch (e) { setError(e instanceof Error ? e.message : 'Could not create session'); }
  }
  return <main className="sd-page"><div className="sd-page-heading"><div><div className="sd-eyebrow">WORKSPACE</div><h1>Projects</h1><p>Design sessions connected to your repositories.</p></div></div>
    {error && <div className="sd-alert" role="alert">{error}</div>}
    <section className="sd-section"><div className="sd-section-heading"><div><h2>New project</h2><p>Register a repository to start a design session.</p></div></div>
      <form className="sd-project-form" onSubmit={createProject}><label>Project name<input name="name" required placeholder="e.g. Product dashboard" /></label><label>Repository URL<input name="repository_url" type="url" required placeholder="https://github.com/..." /></label><label className="sd-full">Design system notes <span>Optional</span><textarea name="notes" rows={2} placeholder="Links, conventions, or context for your agent" /></label><div className="sd-full"><button className="sd-button sd-primary">Create project</button></div></form>
    </section>
    <section className="sd-section"><div className="sd-section-heading"><div><h2>Recent projects</h2><p>Open a session or start a new one.</p></div><span className="sd-muted">{projects.length} projects</span></div>
      {loading ? <p className="sd-empty">Loading projects…</p> : !projects.length ? <p className="sd-empty">No projects yet. Create one above to get started.</p> : projects.map(project => <article className="sd-project" key={project.id}><div className="sd-project-header"><div><h3>{project.name}</h3>{project.repository_url && <a href={project.repository_url} target="_blank" rel="noreferrer">{project.repository_url} ↗</a>}</div></div>
        <div className="sd-session-list">{(sessions[project.id] || []).length === 0 ? <p className="sd-muted">No sessions yet.</p> : (sessions[project.id] || []).map(session => <div className="sd-session-row" key={session.id}><div><strong>{session.title}</strong><span className="sd-status">{session.status || 'draft'}</span></div><button className="sd-button" onClick={() => onOpen(project, session)}>Open in editor</button></div>)}</div>
        <form className="sd-new-session" onSubmit={e => void createSession(e, project)}><label className="sr-only" htmlFor={`session-${project.id}`}>New session title</label><input id={`session-${project.id}`} name="title" required placeholder="New session title"/><button className="sd-button">New session</button></form>
      </article>)}
    </section></main>;
}
