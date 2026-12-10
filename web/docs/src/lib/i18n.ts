/**
 * The docs' languages and the text around the articles. Each article is a Markdown file per
 * language (src/content/<language>/<slug>.md); what is here is the frame: the header, the
 * sidebar's sections, the search and the home page. Russian is typed as English is, so a
 * string added to one and not the other does not compile.
 */

export const LANGUAGES = ['en', 'ru'] as const;

export type Language = (typeof LANGUAGES)[number];

export const DEFAULT_LANGUAGE: Language = 'en';

export function isLanguage(value: string): value is Language {
	return (LANGUAGES as readonly string[]).includes(value);
}

/** The sidebar's sections, in order; each article names one in its front matter. */
export const SECTIONS = ['start', 'auth', 'guides', 'reference'] as const;

export type Section = (typeof SECTIONS)[number];

const en = {
	languageName: 'English',
	title: 'API documentation',
	description:
		'How to sign people in, get tokens and sessions, register accounts and applications, and manage roles through the public and admin APIs.',
	skipToContent: 'Skip to content',
	home: 'Home',
	breadcrumbs: 'Breadcrumbs',
	moreArticles: 'More articles',
	menu: 'Menu',
	navigation: 'Documentation',
	onThisPage: 'On this page',
	previous: 'Previous',
	next: 'Next',
	language: 'Language',
	searchLabel: 'Search the documentation',
	searchPlaceholder: 'Search the docs',
	searchNothing: 'Nothing matches “{query}”.',
	searchCount: 'Results: {count}',
	searchOpen: 'Search (press /)',
	searchShort: 'Search',
	keyMove: 'move',
	keyOpen: 'open',
	keyClose: 'close',
	switchTheme: 'Switch theme',
	themeLabel: 'Switch between the light and dark theme',
	copy: 'Copy',
	copied: 'Copied',
	linkToSection: 'Link to this section',
	notFoundTitle: 'Page not found',
	notFoundText: 'There is no page at this address. Start from the home page or search.',
	heroTitle: 'API documentation',
	heroText:
		'Everything an application, a service or a script needs to sign people in, get tokens, and manage users, roles and applications.',
	popular: 'Popular topics',
	browse: 'Browse by topic',
	sections: {
		start: 'Get started',
		auth: 'Tokens and sessions',
		guides: 'Guides',
		reference: 'API reference'
	} satisfies Record<Section, string>,
	sectionText: {
		start: 'What the APIs are, where they answer, and the rules every endpoint follows.',
		auth: 'Get tokens and sessions, register accounts and applications, and work with roles.',
		guides: 'Call the admin API from a program and check tokens at your own API.',
		reference: 'Every endpoint of the provider, the account API and the admin API.'
	} satisfies Record<Section, string>
};

export type Text = typeof en;

const ru: Text = {
	languageName: 'Русский',
	title: 'Документация API',
	description:
		'Как выполнять вход, получать токены и сессии, регистрировать аккаунты и приложения и управлять ролями через публичный API и API администрирования.',
	skipToContent: 'Перейти к содержимому',
	home: 'Главная',
	breadcrumbs: 'Навигационная цепочка',
	moreArticles: 'Другие статьи',
	menu: 'Меню',
	navigation: 'Документация',
	onThisPage: 'На этой странице',
	previous: 'Назад',
	next: 'Далее',
	language: 'Язык',
	searchLabel: 'Поиск по документации',
	searchPlaceholder: 'Поиск по документации',
	searchNothing: 'По запросу «{query}» ничего не найдено.',
	searchCount: 'Найдено: {count}',
	searchOpen: 'Поиск (клавиша /)',
	searchShort: 'Поиск',
	keyMove: 'выбрать',
	keyOpen: 'открыть',
	keyClose: 'закрыть',
	switchTheme: 'Сменить тему',
	themeLabel: 'Переключить светлую и тёмную тему',
	copy: 'Копировать',
	copied: 'Скопировано',
	linkToSection: 'Ссылка на этот раздел',
	notFoundTitle: 'Страница не найдена',
	notFoundText:
		'По этому адресу страницы нет. Начните с главной страницы или воспользуйтесь поиском.',
	heroTitle: 'Документация API',
	heroText:
		'Всё, что нужно приложению, сервису или скрипту, чтобы выполнять вход, получать токены и управлять пользователями, ролями и приложениями.',
	popular: 'Популярные темы',
	browse: 'Разделы',
	sections: {
		start: 'Начало работы',
		auth: 'Токены и сессии',
		guides: 'Руководства',
		reference: 'Справочник API'
	},
	sectionText: {
		start: 'Что это за API, где они отвечают и каким правилам следует каждый endpoint.',
		auth: 'Получение токенов и сессий, регистрация аккаунтов и приложений, работа с ролями.',
		guides: 'Вызов API администрирования из программы и проверка токенов в вашем API.',
		reference: 'Все endpoints провайдера, API аккаунта и API администрирования.'
	}
};

export const TEXT: Record<Language, Text> = { en, ru };

/** A sentence with its {placeholders} filled in. */
export function format(sentence: string, values: Record<string, string | number>): string {
	return sentence.replace(/\{(\w+)\}/g, (whole, name: string) =>
		name in values ? String(values[name]) : whole
	);
}
