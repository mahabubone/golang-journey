export const locales = ['en', 'bn'] as const;
export type Locale = (typeof locales)[number];

// Short URL paths (/en/, /bn/) map to these BCP 47 codes in html lang and hreflang.
export const localeCodes: Record<Locale, string> = {
  en: 'en-US',
  bn: 'bn-BD',
};

export const languageNames: Record<Locale, string> = {
  en: 'English',
  bn: 'বাংলা',
};

const en = {
  'nav.topics': 'Topics',
  'nav.method': 'Method',
  'nav.github': 'GitHub',
  'footer.tagline': 'Learn · Understand · Practice — one Go topic at a time.',
  'footer.source': 'Source on GitHub',
  'footer.license': 'MIT License',
  'home.eyebrow': 'A hands-on Go notebook',
  'home.title': 'Learn Go, one small module at a time.',
  'home.lede':
    'Each topic is a real, runnable Go module paired with a guide that moves from learn to understand to practice. Read it, run it, change it, break it.',
  'home.start': 'Start with topic 01',
  'home.howToStudy': 'How to study here',
  'home.topics': 'Topics',
  'home.published': 'published · numbered in learning order',
  'home.method': 'The method',
  'home.threePasses': 'Three passes over every topic',
  'home.readMethod': 'Read the full method →',
  'learn.title': 'Learn',
  'learn.desc': 'Gather the new words and ideas. Follow the linked docs before touching the code.',
  'understand.title': 'Understand',
  'understand.desc': 'Walk through the code line by line. Explain it out loud in your own words.',
  'practice.title': 'Practice',
  'practice.desc': 'Change it, extend it, break it. Finish only when the checkpoint is all ticks.',
  'topics.heading': 'Topics',
  'topics.lede': 'Start at the top. Each guide includes code, an explanation, and exercises.',
  'topics.indexTitle': 'The index',
  'topic.outcomes': "What you'll be able to do",
  'topic.code': 'View code on GitHub ↗',
  'topic.updated': 'updated',
  'topic.start': '← Start of the journey',
  'topic.more': 'More topics coming →',
  'topic.label': 'Topic',
  'level.beginner': 'beginner',
  'level.intermediate': 'intermediate',
  'level.advanced': 'advanced',
  'lang.switch': 'Language',
};

export type UiKey = keyof typeof en;

export const ui: Record<Locale, Record<UiKey, string>> = {
  en,
  bn: {
    'nav.topics': 'টপিক',
    'nav.method': 'পদ্ধতি',
    'nav.github': 'গিটহাব',
    'footer.tagline': 'শিখুন · বুঝুন · অনুশীলন — একসময়ে একটি Go টপিক।',
    'footer.source': 'GitHub-এ উৎস',
    'footer.license': 'MIT লাইসেন্স',
    'home.eyebrow': 'হাতে-কলমে Go নোটবুক',
    'home.title': 'Go শিখুন, একসময়ে এক ছোট মডিউল করে।',
    'home.lede':
      'প্রতিটি টপিক একটি বাস্তব, চালনাযোগ্য Go মডিউল — সাথে এক গাইড যা শিখুন থেকে বুঝুন আর অনুশীলন পর্যন্ত নিয়ে যায়। পড়ুন, চালান, বদলান, ভেঙে দেখুন।',
    'home.start': 'টপিক 01 দিয়ে শুরু করুন',
    'home.howToStudy': 'এখানে কীভাবে পড়বেন',
    'home.topics': 'টপিকসমূহ',
    'home.published': 'টি প্রকাশিত · শিক্ষার ক্রম অনুযায়ী নম্বরযুক্ত',
    'home.method': 'পদ্ধতি',
    'home.threePasses': 'প্রতিটি টপিকে তিন ধাপ',
    'home.readMethod': 'সম্পূর্ণ পদ্ধতি পড়ুন →',
    'learn.title': 'শিখুন',
    'learn.desc': 'নতুন শব্দ ও ধারণা সংগ্রহ করুন। কোডে হাত দেওয়ার আগে দেওয়া লিংকগুলোর ডকুমেন্টেশন পড়ুন।',
    'understand.title': 'বুঝুন',
    'understand.desc': 'কোড লাইন-প্রতি-লাইন অনুসরণ করুন। নিজের কথায় জোরে বলে ব্যাখ্যা করুন।',
    'practice.title': 'অনুশীলন',
    'practice.desc': 'বদলান, বাড়ান, ভেঙে দেখুন। চেকপয়েন্টের সব টিক না হওয়া পর্যন্ত এগোনোর চেষ্টা করবেন না।',
    'topics.heading': 'টপিকসমূহ',
    'topics.lede': 'উপর থেকে শুরু করুন। প্রতিটি গাইডে আছে কোড, ব্যাখ্যা এবং অনুশীলন।',
    'topics.indexTitle': 'সূচক',
    'topic.outcomes': 'এই টপিকের পর আপনি করতে পারবেন',
    'topic.code': 'GitHub-এ কোড দেখুন ↗',
    'topic.updated': 'হালনাগাদ',
    'topic.start': '← যাত্রার শুরু',
    'topic.more': 'আরও টপিক আসছে →',
    'topic.label': 'টপিক',
    'level.beginner': 'শিক্ষানবিশ',
    'level.intermediate': 'মধ্যবর্তী',
    'level.advanced': 'উন্নত',
    'lang.switch': 'ভাষা',
  },
};

export function t(locale: Locale, key: UiKey): string {
  return ui[locale][key];
}
