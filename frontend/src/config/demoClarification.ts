import type { Locale } from '../i18n/types';
import type { ClarificationQuestion } from '../services/wailsBridge';

type DemoCopy = {
  audience: [string, string, string, string];
  pages: [string, string, string, string];
  preferences: [string, string, string, string];
};

const copyByLocale: Record<Locale, DemoCopy> = {
  en: {
    audience: ['What is the primary target audience?', 'Developers', 'Enterprise Teams', 'End Users'],
    pages: ['Which pages should be generated?', 'Home', 'Dashboard', 'Settings'],
    preferences: ['Any specific design preferences or color palettes?', 'Which core features are needed?', 'What should the main screen highlight?', 'Which actions should be in the navigation?'],
  },
  zh: {
    audience: ['目标用户是谁？', '开发者', '企业团队', '终端用户'],
    pages: ['需要生成哪些页面？', '首页', '仪表盘', '设置'],
    preferences: ['偏好什么配色？', '需要哪些核心功能？', '主界面应突出什么？', '导航中需要哪些操作？'],
  },
  es: {
    audience: ['¿A quién se dirige la aplicación?', 'Desarrolladores', 'Equipos empresariales', 'Usuarios finales'],
    pages: ['¿Qué páginas se deben generar?', 'Inicio', 'Panel', 'Configuración'],
    preferences: ['¿Qué colores prefieres?', '¿Qué funciones son imprescindibles?', '¿Qué debe destacar en la pantalla principal?', '¿Qué acciones debe incluir la navegación?'],
  },
  pt: {
    audience: ['Qual é o público principal?', 'Desenvolvedores', 'Equipes empresariais', 'Usuários finais'],
    pages: ['Quais páginas devem ser geradas?', 'Início', 'Painel', 'Configurações'],
    preferences: ['Quais cores você prefere?', 'Quais recursos são essenciais?', 'O que a tela principal deve destacar?', 'Quais ações devem estar na navegação?'],
  },
  fr: {
    audience: ['À qui s’adresse l’application ?', 'Développeurs', 'Équipes en entreprise', 'Utilisateurs finaux'],
    pages: ['Quelles pages faut-il générer ?', 'Accueil', 'Tableau de bord', 'Paramètres'],
    preferences: ['Quelles couleurs préférez-vous ?', 'Quelles fonctions sont essentielles ?', 'Que doit mettre en avant l’écran principal ?', 'Quelles actions doivent figurer dans la navigation ?'],
  },
  ja: {
    audience: ['主な利用者は誰ですか？', '開発者', '企業チーム', 'エンドユーザー'],
    pages: ['どのページを生成しますか？', 'ホーム', 'ダッシュボード', '設定'],
    preferences: ['どんな配色が好みですか？', '必要な主な機能は何ですか？', 'メイン画面で何を目立たせますか？', 'ナビゲーションにどんな操作を入れますか？'],
  },
  de: {
    audience: ['Wer ist die Hauptzielgruppe?', 'Entwickler', 'Unternehmensteams', 'Endnutzer'],
    pages: ['Welche Seiten sollen erstellt werden?', 'Startseite', 'Übersicht', 'Einstellungen'],
    preferences: ['Welche Farben bevorzugst du?', 'Welche Funktionen sind wichtig?', 'Was soll auf dem Hauptbildschirm hervorstechen?', 'Welche Aktionen gehören in die Navigation?'],
  },
  ko: {
    audience: ['주요 사용자는 누구인가요?', '개발자', '기업 팀', '최종 사용자'],
    pages: ['어떤 페이지를 생성할까요?', '홈', '대시보드', '설정'],
    preferences: ['어떤 색상을 선호하나요?', '어떤 핵심 기능이 필요한가요?', '메인 화면에서 무엇을 강조할까요?', '탐색 메뉴에 어떤 작업을 넣을까요?'],
  },
  ar: {
    audience: ['من الجمهور المستهدف؟', 'المطورون', 'فرق الشركات', 'المستخدمون النهائيون'],
    pages: ['ما الصفحات التي تريد إنشاءها؟', 'الرئيسية', 'لوحة المعلومات', 'الإعدادات'],
    preferences: ['ما الألوان المفضلة لديك؟', 'ما الوظائف الأساسية المطلوبة؟', 'ما الذي ينبغي إبرازه في الشاشة الرئيسية؟', 'ما الإجراءات التي تريدها في قائمة التنقل؟'],
  },
  id: {
    audience: ['Siapa pengguna utamanya?', 'Pengembang', 'Tim perusahaan', 'Pengguna akhir'],
    pages: ['Halaman apa saja yang perlu dibuat?', 'Beranda', 'Dasbor', 'Pengaturan'],
    preferences: ['Warna apa yang Anda sukai?', 'Fitur utama apa yang diperlukan?', 'Apa yang perlu disorot di layar utama?', 'Tindakan apa yang perlu ada di navigasi?'],
  },
};

export function getDemoClarification(locale: Locale): ClarificationQuestion[] {
  const { audience: [audience, ...audiences], pages: [pages, ...pageOptions], preferences } = copyByLocale[locale];
  const categories = ['palette', 'features', 'ui', 'ui'];
  return [
    { id: 'q1', category: 'features', question: audience, type: 'single_choice', options: audiences, allowCustom: true },
    { id: 'project_pages', category: 'ui', question: pages, type: 'multi_choice', options: pageOptions, allowCustom: true },
    ...preferences.map((question, index): ClarificationQuestion => ({
      id: `q${index + 2}`,
      category: categories[index],
      question,
      type: 'text',
    })),
  ];
}
