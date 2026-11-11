import { ThemeToggle } from '../../app/theme';
import { Wordmark } from '../../components/shared/Logo';
import { ThirdPartyLicensesFooter } from '../../components/ThirdPartyLicensesFooter';
import type { ReactNode } from 'react';

export function SetupLayout({ demo = false, children }: { demo?: boolean; children: ReactNode }) {
 return (
  <div className="setup">
   <aside className="setup-aside">
    <div className="brand setup-brand">
     <Wordmark label="OpsWatch AI" />
     <ThemeToggle />
    </div>
    <div className="setup-copy setup-intro">
     <div className="field-label">{demo ? 'MODO DEMONSTRAÇÃO' : 'INSTALAÇÃO LOCAL'}</div>
     <h1>Uma camada de investigação para sua operação.</h1>
     <p className="muted">{demo ? 'Explore os fluxos com dados fictícios.' : 'Gerencie sua instância auto-hospedada.'}</p>
    </div>
   </aside>
   <main className="setup-main">
    <div className="setup-content">
     {demo && <div className="notice mode-notice">Modo demonstração · dados fictícios. <a href={import.meta.env.BASE_URL}>Abrir instalação real</a></div>}
     {children}
     <ThirdPartyLicensesFooter />
    </div>
   </main>
  </div>
 );
}
