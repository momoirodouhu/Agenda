import type { Row } from '../row';

/** Strings of the Members and Advanced settings tabs. */
export const settingsAdmin = {
	'members.calendars': ['Calendars', 'Calendriers', 'Calendarios', 'Kalender'],
	'members.calendarsText': [
		'Share a personal calendar with other users by email address.',
		'Partagez un calendrier personnel avec d’autres utilisateurs par adresse email.',
		'Comparte un calendario personal con otros usuarios por dirección de correo.',
		'Teile einen persönlichen Kalender per E-Mail-Adresse mit anderen Nutzern.'
	],
	'members.newCalendar': ['New calendar', 'Nouveau calendrier', 'Nuevo calendario', 'Neuer Kalender'],
	'members.empty': [
		'No calendar yet. Create one to start sharing.',
		'Aucun calendrier pour l’instant. Créez-en un pour commencer à partager.',
		'Todavía no hay calendarios. Crea uno para empezar a compartir.',
		'Noch kein Kalender. Erstelle einen, um mit dem Teilen zu beginnen.'
	],
	'members.colCalendar': ['Calendar', 'Calendrier', 'Calendario', 'Kalender'],
	'members.colType': ['Type', 'Type', 'Tipo', 'Typ'],
	'members.colRole': ['Your role', 'Votre rôle', 'Tu rol', 'Deine Rolle'],
	'members.typePersonal': ['Personal', 'Personnel', 'Personal', 'Persönlich'],
	'members.typeShared': ['Shared', 'Partagé', 'Compartido', 'Geteilt'],
	'members.manage': ['Manage', 'Gérer', 'Gestionar', 'Verwalten'],
	'members.manageAria': ['Manage {name}', 'Gérer {name}', 'Gestionar {name}', '{name} verwalten'],
	'members.toastCreated': ['Calendar created.', 'Calendrier créé.', 'Calendario creado.', 'Kalender erstellt.'],
	'members.toastUpdated': [
		'Calendar updated.',
		'Calendrier mis à jour.',
		'Calendario actualizado.',
		'Kalender aktualisiert.'
	],
	'members.toastDeleted': [
		'Calendar deleted.',
		'Calendrier supprimé.',
		'Calendario eliminado.',
		'Kalender gelöscht.'
	],
	'advanced.instance': ['Instance', 'Instance', 'Instancia', 'Instanz'],
	'advanced.instanceText': [
		'The facts to quote when you open a ticket about a self-hosted install.',
		'Les faits à citer quand vous ouvrez un ticket sur une installation auto-hébergée.',
		'Los datos que citar al abrir un ticket sobre una instalación autoalojada.',
		'Die Angaben, die du nennst, wenn du ein Ticket zu einer selbst gehosteten Installation öffnest.'
	],
	'advanced.interface': ['Interface', 'Interface', 'Interfaz', 'Oberfläche'],
	'advanced.interfaceText': [
		'This application is the web client of the Agenda API, served by the same binary.',
		'Cette application est le client web de l’API Agenda, servi par le même binaire.',
		'Esta aplicación es el cliente web de la API de Agenda, servido por el mismo binario.',
		'Diese Anwendung ist der Web-Client der Agenda-API, ausgeliefert von derselben Binärdatei.'
	],
	'advanced.sso': ['Single sign-on', 'Authentification unique', 'Inicio de sesión único', 'Single Sign-on'],
	'advanced.ssoText': [
		'OIDC federation to your identity provider, the only way to sign in. Enabled by OIDC_ISSUER on the server.',
		'Fédération OIDC vers votre fournisseur d’identité, la seule façon de se connecter. Activée par OIDC_ISSUER côté serveur.',
		'Federación OIDC con tu proveedor de identidad, la única forma de iniciar sesión. Se activa con OIDC_ISSUER en el servidor.',
		'OIDC-Föderation zum Identitätsanbieter, die einzige Anmeldemöglichkeit. Wird serverseitig durch OIDC_ISSUER aktiviert.'
	],
	'advanced.enabled': ['Enabled', 'Activée', 'Activado', 'Aktiviert'],
	'advanced.notConfigured': ['Not configured', 'Non configurée', 'Sin configurar', 'Nicht konfiguriert'],
	'advanced.checking': ['Checking…', 'Vérification…', 'Comprobando…', 'Prüfe…'],
	'advanced.encryption': [
		'OIDC token encryption',
		'Chiffrement des jetons OIDC',
		'Cifrado de los tokens OIDC',
		'Verschlüsselung der OIDC-Tokens'
	],
	'advanced.encryptionText': [
		'ENCRYPTION_KEY encrypts the identity provider’s tokens at rest. Without it they are stored in clear.',
		'ENCRYPTION_KEY chiffre au repos les jetons rendus par le fournisseur d’identité. Sans elle ils sont stockés en clair.',
		'ENCRYPTION_KEY cifra en reposo los tokens del proveedor de identidad. Sin ella se guardan en claro.',
		'ENCRYPTION_KEY verschlüsselt die Tokens des Identitätsanbieters im Ruhezustand. Ohne sie werden sie im Klartext gespeichert.'
	],
	'advanced.keySet': ['Key set', 'Clé définie', 'Clave definida', 'Schlüssel gesetzt'],
	'advanced.keyMissing': ['No key', 'Aucune clé', 'Sin clave', 'Kein Schlüssel'],
	'advanced.interop': ['Interoperability', 'Interopérabilité', 'Interoperabilidad', 'Interoperabilität'],
	'advanced.interopText': [
		'What other software can read without going through this interface.',
		'Ce que d’autres logiciels peuvent lire sans passer par cette interface.',
		'Lo que otro software puede leer sin pasar por esta interfaz.',
		'Was andere Software lesen kann, ohne diese Oberfläche zu nutzen.'
	],
	'advanced.endpoint': ['CalDAV endpoint', 'Point d’accès CalDAV', 'Punto de acceso CalDAV', 'CalDAV-Endpunkt'],
	'advanced.endpointText': [
		'The root of the CalDAV server. Credentials and per-client details are in the API tab.',
		'Racine du serveur CalDAV. Les identifiants et le détail par client sont dans l’onglet API.',
		'La raíz del servidor CalDAV. Las credenciales y el detalle por cliente están en la pestaña API.',
		'Die Wurzel des CalDAV-Servers. Zugangsdaten und Details je Client stehen im Tab API.'
	],
	'advanced.discovery': ['Discovery', 'Découverte', 'Descubrimiento', 'Erkennung'],
	'advanced.discoveryText': [
		'Clients that can do it find the server on their own from the domain.',
		'Les clients qui savent le faire trouvent le serveur tout seuls à partir du domaine.',
		'Los clientes que saben hacerlo encuentran el servidor por sí solos a partir del dominio.',
		'Clients, die das können, finden den Server allein anhand der Domain.'
	],
	'advanced.export': ['Calendar export', 'Export d’un calendrier', 'Exportar un calendario', 'Kalenderexport'],
	'advanced.exportText': [
		'A CalDAV client fetches the original ICS, alarms and recurrences included; Agenda has no separate export to maintain.',
		'Un client CalDAV récupère l’ICS d’origine, alarmes et récurrences comprises : Agenda n’a pas d’export séparé à maintenir.',
		'Un cliente CalDAV obtiene el ICS original, con alarmas y recurrencias incluidas: Agenda no tiene una exportación aparte que mantener.',
		'Ein CalDAV-Client holt das Original-ICS samt Alarmen und Wiederholungen; Agenda muss keinen separaten Export pflegen.'
	],
	'advanced.connect': ['Connect a client', 'Connecter un client', 'Conectar un cliente', 'Client verbinden'],
	'advanced.danger': ['Danger zone', 'Zone de danger', 'Zona de peligro', 'Gefahrenzone'],
	'advanced.dangerAlert': [
		'Agenda has nothing destructive at account level: an account is an identity and owns no data of its own. What destroys belongs to the object concerned (a calendar, a token) and happens where that object is managed.',
		'Agenda n’a rien de destructif au niveau du compte : un compte est une identité, il ne possède aucune donnée en propre. Ce qui détruit appartient à l’objet concerné — un calendrier, un token — et se fait là où cet objet se gère.',
		'Agenda no tiene nada destructivo a nivel de cuenta: una cuenta es una identidad y no posee datos propios. Lo que destruye pertenece al objeto afectado (un calendario, un token) y se hace donde se gestiona ese objeto.',
		'Agenda hat auf Kontoebene nichts Zerstörerisches: Ein Konto ist eine Identität und besitzt keine eigenen Daten. Was zerstört, gehört zum jeweiligen Objekt (Kalender, Token) und geschieht dort, wo dieses Objekt verwaltet wird.'
	],
	'advanced.openCalendars': ['Open calendars', 'Ouvrir les calendriers', 'Abrir calendarios', 'Kalender öffnen'],
	'advanced.openApi': ['Open the API tab', 'Ouvrir l’onglet API', 'Abrir la pestaña API', 'Tab API öffnen'],
} satisfies Record<string, Row>;
