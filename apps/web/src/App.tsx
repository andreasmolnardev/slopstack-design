import { useEffect, useState } from 'react';
import HomeScreen from './components/HomeScreen';
import SettingsView from './components/SettingsView';
import { CanvasEditor } from './components/editor/CanvasEditor';
import type { DesignProject, DesignSession } from './canvas/types';

type Selection = { project: DesignProject; session: DesignSession };
export default function App() {
  const [token, setToken] = useState(() => localStorage.getItem('design-token') || '');
  const [email, setEmail] = useState(() => localStorage.getItem('design-email') || '');
  const [view, setView] = useState<'home' | 'editor' | 'settings'>('home');
  const [selection, setSelection] = useState<Selection | null>(null);
  const [error, setError] = useState('');
  useEffect(() => {
    const id = new URLSearchParams(location.search).get('session');
    if (!id || !token) return;
    const headers = { Authorization: `Bearer ${token}` };
    fetch(`/api/design/sessions/${encodeURIComponent(id)}`, { headers }).then(r => { if (!r.ok) throw new Error('Could not open session'); return r.json(); }).then(async session => {
      const response = await fetch('/api/design/projects', { headers }); if (!response.ok) throw new Error('Could not load project');
      const projects: DesignProject[] = await response.json(); const project = projects.find(p => p.id === session.project);
      if (!project) throw new Error('Project not found'); setSelection({ project, session }); setView('editor');
    }).catch(e => setError(e.message));
  }, [token]);
  async function signIn(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault(); const data = new FormData(e.currentTarget);
    try { const response = await fetch('/api/collections/users/auth-with-password', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ identity: data.get('identity'), password: data.get('password') }) }); if (!response.ok) throw new Error('Email or password was not accepted.'); const result = await response.json(); const address = result.record?.email || String(data.get('identity')); localStorage.setItem('design-token', result.token); localStorage.setItem('design-email', address); setEmail(address); setToken(result.token); setError(''); }
    catch (err) { setError(err instanceof Error ? err.message : 'Could not sign in.'); }
  }
  function signOut() { localStorage.removeItem('design-token'); localStorage.removeItem('design-email'); setToken(''); setEmail(''); setSelection(null); setView('home'); history.replaceState(null, '', location.pathname); }
  if (!token) return <main className="sd-auth-shell"><form className="sd-auth" onSubmit={signIn}><div className="sd-brandmark">S</div><div className="sd-eyebrow">SLOPSTACK DESIGN</div><h1>Sign in</h1><p>Use your workspace account to continue.</p><label>Email<input name="identity" type="email" required autoComplete="username" /></label><label>Password<input name="password" type="password" required autoComplete="current-password" /></label>{error && <div className="sd-alert" role="alert">{error}</div>}<button className="sd-button sd-primary">Sign in</button></form></main>;
  return <div className="sd-app"><header className="sd-shellbar"><button className="sd-brand" onClick={() => setView('home')}><span className="sd-brandmark">S</span> Slopstack <span>Design</span></button><nav aria-label="Main navigation"><button className={view === 'home' ? 'active' : ''} onClick={() => setView('home')}>Home</button><button className={view === 'editor' ? 'active' : ''} disabled={!selection} onClick={() => setView('editor')}>Editor</button><button className={view === 'settings' ? 'active' : ''} onClick={() => setView('settings')}>Settings</button></nav><span className="sd-account">{email || 'Workspace'}</span></header>{error && <div className="sd-alert" role="alert">{error}</div>}{view === 'home' && <HomeScreen token={token} onOpen={(project, session) => { setSelection({ project, session }); setView('editor'); history.replaceState(null, '', `?session=${encodeURIComponent(session.id)}`); }} />}{view === 'settings' && <SettingsView token={token} email={email} onSignOut={signOut} />}{view === 'editor' && selection && <CanvasEditor token={token} project={selection.project} session={selection.session} onBackHome={() => { setView('home'); history.replaceState(null, '', location.pathname); }} onOpenSettings={() => setView('settings')} />}</div>;
}
