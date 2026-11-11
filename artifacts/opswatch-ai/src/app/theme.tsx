import { useCallback, useEffect, useState } from 'react';
import { Moon, Sun } from 'lucide-react';

export type Theme = 'light' | 'dark';
const KEY = 'opswatch-theme';

function systemTheme(): Theme {
 return typeof window !== 'undefined' && window.matchMedia?.('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
}
function storedTheme(): Theme | null {
 try { const value = localStorage.getItem(KEY); return value === 'light' || value === 'dark' ? value : null; } catch { return null; }
}
function currentTheme(): Theme {
 const attr = document.documentElement.dataset.theme;
 return attr === 'light' || attr === 'dark' ? attr : storedTheme() ?? systemTheme();
}

/** Aplica o tema com uma transição suave quando o navegador suporta View Transitions. */
export function applyTheme(theme: Theme, persist = true) {
 const apply = () => { document.documentElement.dataset.theme = theme; };
 const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
 const start = (document as Document & { startViewTransition?: (cb: () => void) => unknown }).startViewTransition;
 if (start && !reduced) start.call(document, apply); else apply();
 if (persist) { try { localStorage.setItem(KEY, theme); } catch { /* armazenamento indisponível: o tema vale só para esta sessão */ } }
}

export function useTheme() {
 const [theme, setTheme] = useState<Theme>(currentTheme);
 useEffect(() => {
  // Sem escolha salva, acompanha o tema do sistema.
  const media = window.matchMedia('(prefers-color-scheme: light)');
  const onChange = () => { if (!storedTheme()) { const next = systemTheme(); applyTheme(next, false); setTheme(next); } };
  media.addEventListener('change', onChange);
  return () => media.removeEventListener('change', onChange);
 }, []);
 const toggle = useCallback(() => {
  const next: Theme = currentTheme() === 'dark' ? 'light' : 'dark';
  applyTheme(next);
  setTheme(next);
 }, []);
 return { theme, toggle };
}

export function ThemeToggle() {
 const { theme, toggle } = useTheme();
 const next = theme === 'dark' ? 'claro' : 'escuro';
 return <button type="button" className="icon-button theme-toggle" onClick={toggle} aria-label={`Mudar para o tema ${next}`} title={`Tema ${next}`}>
  {theme === 'dark' ? <Sun aria-hidden="true"/> : <Moon aria-hidden="true"/>}
 </button>;
}
