import { ThemeToggle } from '../../app/theme';
import { Wordmark } from '../../components/shared/Logo';
import { ThirdPartyLicensesFooter } from '../../components/ThirdPartyLicensesFooter';
import { Ambient, useContentReveal } from '../../app/motion';
import { useRef, type ReactNode } from 'react';

export function SetupLayout({ demo = false, children }: { demo?: boolean; children: ReactNode }) {
 const contentRef = useRef<HTMLDivElement>(null);
 useContentReveal(contentRef);
 return (
  <><Ambient />
  <div className="setup">
   <aside className="setup-aside">
    <div className="brand setup-brand">
     <Wordmark label="OpsWatch AI" />
     <ThemeToggle />
    </div>
    <div className="setup-copy setup-intro">
     <h1>Uma camada de investigação para sua operação.</h1>
     <p className="muted">{demo ? 'Explore os fluxos com dados fictícios.' : 'Gerencie sua instância auto-hospedada.'}</p>
    </div>
   </aside>
   <main className="setup-main">
    <div className="setup-content" ref={contentRef}>
     {demo && <div className="notice mode-notice">Modo demonstração · dados fictícios. <a href={import.meta.env.BASE_URL}>Abrir instalação real</a></div>}
     {children}
     <ThirdPartyLicensesFooter />
    </div>
   </main>
  </div>
  </>
 );
}
