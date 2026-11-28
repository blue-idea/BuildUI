import { useLocation } from "react-router-dom";
import { useEffect } from "react";
import { useI18n } from "../i18n/runtime";

const NotFound = () => {
  const location = useLocation();
  const { t } = useI18n();

  useEffect(() => {
    console.error("404 Error: User attempted to access non-existent route:", location.pathname);
  }, [location.pathname]);

  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-100">
      <div className="text-center">
        <h1 className="text-4xl font-bold text-gray-900">404</h1>
        <p className="mt-2 text-xl text-gray-600">{t('notFound.description')}</p>
        <a href="/" className="mt-4 inline-block text-blue-500 hover:text-blue-700 underline">
          {t('notFound.home')}
        </a>
      </div>
    </div>
  );
};

export default NotFound;
