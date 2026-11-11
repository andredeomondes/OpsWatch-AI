import { useEffect, useRef, type RefObject } from 'react';
import gsap from 'gsap';

const reducedMotion = () => typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/** Orbes de fundo que dão o que desfocar ao vidro. Deriva lenta, sem custo de layout. */
export function Ambient() {
 const ref = useRef<HTMLDivElement>(null);
 useEffect(() => {
  if (reducedMotion()) return;
  const ctx = gsap.context(() => {
   gsap.to('.orb-a', { x: 90, y: 70, duration: 19, repeat: -1, yoyo: true, ease: 'sine.inOut' });
   gsap.to('.orb-b', { x: -80, y: 90, duration: 23, repeat: -1, yoyo: true, ease: 'sine.inOut' });
   gsap.to('.orb-c', { x: 70, y: -60, duration: 27, repeat: -1, yoyo: true, ease: 'sine.inOut' });
  }, ref);
  return () => ctx.revert();
 }, []);
 return <div className="ambient" aria-hidden="true" ref={ref}><i className="orb orb-a"/><i className="orb orb-b"/><i className="orb orb-c"/></div>;
}

/**
 * Entrada suave do conteúdo da tela. Observa os filhos diretos do container:
 * toda tela nova, e todo bloco que chega depois dos dados, entra uma vez só.
 */
export function useContentReveal(ref: RefObject<HTMLElement | null>) {
 useEffect(() => {
  const el = ref.current;
  if (!el || reducedMotion()) return;
  const run = (nodes: Element[]) => {
   if (!nodes.length) return;
   gsap.fromTo(nodes, { autoAlpha: 0, y: 14 }, { autoAlpha: 1, y: 0, duration: 0.55, ease: 'power3.out', stagger: 0.05, clearProps: 'transform,opacity,visibility' });
   const rows = nodes.flatMap(node => Array.from(node.querySelectorAll('tbody tr')).slice(0, 12));
   if (rows.length) gsap.fromTo(rows, { opacity: 0, x: -8 }, { opacity: 1, x: 0, duration: 0.4, ease: 'power2.out', stagger: 0.03, delay: 0.18, clearProps: 'transform,opacity' });
  };
  run(Array.from(el.children));
  const observer = new MutationObserver(list => run(list.flatMap(m => Array.from(m.addedNodes)).filter((n): n is Element => n.nodeType === 1)));
  observer.observe(el, { childList: true });
  return () => observer.disconnect();
 }, [ref]);
}
