/** Logo com uma imagem por tema. A troca é feita por CSS em [data-theme], sem filtros nem flash. */
const base = () => import.meta.env.BASE_URL;

export function Wordmark({ label = '' }: { label?: string }) {
 return <span className="brand-wordmark" role={label ? 'img' : undefined} aria-label={label || undefined}>
  <img className="logo-dark" src={base() + 'opswatch-wordmark-transparent.png'} width={384} height={101} alt="" />
  <img className="logo-light" src={base() + 'opswatch-wordmark-light.png'} width={384} height={101} alt="" />
 </span>;
}

export function BrandIcon() {
 return <span className="brand-icon" aria-hidden="true">
  <img className="logo-dark" src={base() + 'opswatch-icon-transparent.png'} width={96} height={96} alt="" />
  <img className="logo-light" src={base() + 'opswatch-icon-light.png'} width={96} height={96} alt="" />
 </span>;
}
