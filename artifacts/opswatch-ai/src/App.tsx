import { lazy, Suspense } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import LocalApp from './features/setup/LocalApp';
import { SetupLayout } from './features/setup/SetupLayout';

const DemoApp = lazy(() => import('./DemoApp'));
const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } } });

export default function App() {
 const base = import.meta.env.BASE_URL.replace(/\/$/, '');
 const demoBase = base + '/demo';
 const pathname = window.location.pathname;
 const demo = pathname === demoBase || pathname.startsWith(demoBase + '/');

 return (
  <QueryClientProvider client={queryClient}>
   <BrowserRouter basename={demo ? demoBase : base || '/'}>
    {demo ? (
     <Suspense fallback={<SetupLayout demo><p role="status">Abrindo demonstração…</p></SetupLayout>}>
      <DemoApp />
     </Suspense>
    ) : <LocalApp />}
   </BrowserRouter>
  </QueryClientProvider>
 );
}
