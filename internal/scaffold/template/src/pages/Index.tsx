import { useI18n } from "../i18n/runtime";
import { LanguagePicker } from "../i18n/web";

const Index = () => {
  const { t } = useI18n();
  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-100">
      <div className="text-center">
        <h1 className="text-4xl font-bold mb-4">{t('home.title')}</h1>
        <p className="text-xl text-gray-600">
          {t('home.description')}
        </p>
        <LanguagePicker />
      </div>
    </div>
  );
};

export default Index;
