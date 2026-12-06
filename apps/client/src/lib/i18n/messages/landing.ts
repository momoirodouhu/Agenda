import type { Row } from '../row';

/** Strings of the public landing page. */
export const landing = {
	'landing.title': [
		"Agenda · Your team's week, in one place",
		'Agenda · La semaine de l’équipe, au même endroit',
		'Agenda · La semana del equipo, en un solo lugar',
		'Agenda · Die Woche des Teams an einem Ort'
	],
	'landing.description': [
		'Meetings, deadlines and team availability, synced to your phone and your computer.',
		'Rendez-vous, échéances et disponibilités de l’équipe, synchronisés sur votre téléphone et votre ordinateur.',
		'Citas, plazos y disponibilidad del equipo, sincronizados en tu móvil y tu ordenador.',
		'Termine, Fristen und Verfügbarkeiten des Teams, synchron auf Telefon und Computer.'
	],
	'landing.heroTitle': [
		"Your team's week, in one place.",
		'La semaine de l’équipe, au même endroit.',
		'La semana del equipo, en un solo lugar.',
		'Die Woche des Teams an einem Ort.'
	],
	'landing.heroText': [
		'Meetings, deadlines and team availability, synced to your phone and your computer.',
		'Rendez-vous, échéances et disponibilités de l’équipe, synchronisés sur votre téléphone et votre ordinateur.',
		'Citas, plazos y disponibilidad del equipo, sincronizados en tu móvil y tu ordenador.',
		'Termine, Fristen und Verfügbarkeiten des Teams, synchron auf Telefon und Computer.'
	],
	'landing.dev.line': [
		'Open source. CalDAV sync, an API and an MCP server.',
		'Code ouvert. Synchro CalDAV, une API et un serveur MCP.',
		'Código abierto. Sincronización CalDAV, una API y un servidor MCP.',
		'Open Source. CalDAV-Sync, eine API und ein MCP-Server.'
	],
	'landing.dev.caldav': [
		'Server address for Apple Calendar, Thunderbird and DAVx⁵: {origin}/dav/',
		'Adresse du serveur pour Calendrier Apple, Thunderbird et DAVx⁵ : {origin}/dav/',
		'Dirección del servidor para Calendario de Apple, Thunderbird y DAVx⁵: {origin}/dav/',
		'Serveradresse für Apple Kalender, Thunderbird und DAVx⁵: {origin}/dav/'
	],
	'landing.dev.api': [
		'Calendars and events over HTTP, with a reference.',
		'Agendas et événements en HTTP, avec une référence.',
		'Calendarios y eventos por HTTP, con referencia.',
		'Kalender und Termine per HTTP, mit Referenz.'
	],
	'landing.dev.mcp': [
		'Let an assistant read and book events at {origin}/mcp',
		'Un assistant lit et crée vos événements via {origin}/mcp',
		'Un asistente lee y crea eventos en {origin}/mcp',
		'Ein Assistent liest und erstellt Termine über {origin}/mcp'
	],
	'landing.dev.selfHost': [
		'https://github.com/momoirodouhu/Agenda/tree/main/docs/deployment.md',
		'https://github.com/momoirodouhu/Agenda/tree/main/docs/deployment.md',
		'https://github.com/momoirodouhu/Agenda/tree/main/docs/deployment.md',
		'https://github.com/momoirodouhu/Agenda/tree/main/docs/deployment.md'
	],
	'landing.dev.source': [
		'The code on GitHub, AGPL-3.0.',
		'Le code sur GitHub, sous AGPL-3.0.',
		'El código en GitHub, AGPL-3.0.',
		'Der Code auf GitHub, AGPL-3.0.'
	],
	'downloads.title': ['Download Agenda', 'Télécharger Agenda', 'Descargar Agenda', 'Agenda herunterladen'],
	'landing.download.text': [
		'Install the CLI, then run agenda login.',
		'Installez le CLI, puis lancez agenda login.',
		'Instala la CLI y ejecuta agenda login.',
		'Installiere die CLI und führe agenda login aus.'
	],
	'landing.download.kit': ['kit', 'kit', 'kit', 'kit'],
	'landing.download.script': ['Install script', 'Script d’installation', 'Script de instalación', 'Installationsskript']
} satisfies Record<string, Row>;
