import { Suspense } from 'react';
import { BrowserRouter as Router, useRoutes, useLocation } from 'react-router-dom';
import routes from '~react-pages';
import MainLayout from './layouts/MainLayout';
import { AnimatePresence } from 'framer-motion';
import PageTransition from './components/PageTransition';
import AuthMiddleware from './components/AuthMiddleware';
import './App.css'
import LoadingPage from './components/LoadingPage';
import { NotificationContainer } from './components/Notification';
import PanelLayout from './layouts/PanelLayout';
import PreferencesSync from './components/PreferencesSync';
import ErrorBoundary from './components/ErrorBoundary';

function AppRoutes() {
  const element = useRoutes(routes);
  const location = useLocation();

  if (!element) return null;

  return (
    <AnimatePresence mode="wait">
      <div key={location.pathname} className="w-full">
        <PageTransition>
          {element}
        </PageTransition>
      </div>
    </AnimatePresence>
  );
}

const LayoutWrapper = ({ children }: { children: React.ReactNode }) => {
  const location = useLocation();
  const authFlow = ['/', '/signin', '/signup', '/setup', '/forgot-password', '/reset-password', '/verify-email', '/email-verification'];
  const isPanel = !authFlow.some((p) => location.pathname === p || location.pathname.startsWith(`${p}/`));
  const Layout = isPanel ? PanelLayout : MainLayout;
  return (
    <Layout>
      {children}
    </Layout>
  );
}

function App() {
  return (
    <ErrorBoundary>
      <Router>
        <PreferencesSync />
        <AuthMiddleware>
          <LayoutWrapper>
            <Suspense fallback={
              <LoadingPage />
            }>
              <AppRoutes />
            </Suspense>
          </LayoutWrapper>
        </AuthMiddleware>
        <NotificationContainer />
      </Router>
    </ErrorBoundary>
  );
}

export default App;