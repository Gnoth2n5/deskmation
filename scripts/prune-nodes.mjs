import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const rootDir = path.resolve(__dirname, '..');

const nodesDir = path.join(rootDir, 'packages/nodes-base/nodes');
const credsDir = path.join(rootDir, 'packages/nodes-base/credentials');
const pkgPath = path.join(rootDir, 'packages/nodes-base/package.json');
const pkg = JSON.parse(fs.readFileSync(pkgPath, 'utf8'));

const allNodes = fs.readdirSync(nodesDir).filter((f) => fs.statSync(path.join(nodesDir, f)).isDirectory());

const keepNodes = new Set([
	'AiTransform',
	'Airtable',
	'Amqp',
	'Aws',
	'Baserow',
	'Bitbucket',
	'Box',
	'Code',
	'CompareDatasets',
	'Compression',
	'CrateDb',
	'Cron',
	'Crypto',
	'DataTable',
	'Databricks',
	'DateTime',
	'DeepL',
	'Discord',
	'Dropbox',
	'EditImage',
	'Elastic',
	'EmailReadImap',
	'EmailSend',
	'ErrorTrigger',
	'ExecuteCommand',
	'ExecuteWorkflow',
	'ExecutionData',
	'FileMaker',
	'Files',
	'Filter',
	'Flow',
	'Form',
	'FormIo',
	'Formstack',
	'Ftp',
	'Git',
	'Github',
	'Gitlab',
	'Google',
	'GraphQL',
	'Grist',
	'Html',
	'HtmlExtract',
	'HttpRequest',
	'ICalendar',
	'If',
	'Interval',
	'ItemLists',
	'JinaAI',
	'Jwt',
	'Kafka',
	'Ldap',
	'Line',
	'LocalFileTrigger',
	'MQTT',
	'ManualTrigger',
	'Markdown',
	'Mattermost',
	'Merge',
	'MessageAnAgent',
	'Microsoft',
	'MistralAI',
	'MongoDb',
	'MoveBinaryData',
	'MySql',
	'NextCloud',
	'NoOp',
	'NocoDB',
	'OpenAi',
	'Oracle',
	'Perplexity',
	'Postgres',
	'Pushbullet',
	'Pushover',
	'QuestDb',
	'RabbitMQ',
	'ReadBinaryFile',
	'ReadBinaryFiles',
	'ReadPdf',
	'Redis',
	'RenameKeys',
	'RespondToWebhook',
	'Rocketchat',
	'S3',
	'Schedule',
	'SeaTable',
	'Set',
	'Slack',
	'Snowflake',
	'SplitInBatches',
	'SpreadsheetFile',
	'SseTrigger',
	'Ssh',
	'StickyNote',
	'StopAndError',
	'Supabase',
	'Switch',
	'Telegram',
	'TimescaleDb',
	'Totp',
	'Wait',
	'Webhook',
	'WhatsApp',
	'WorkflowTrigger',
	'WriteBinaryFile',
	'Xml',
]);

const toRemoveNodes = allNodes.filter((n) => !keepNodes.has(n));
console.log(`[Prune] Tổng số nodes: ${allNodes.length}`);
console.log(`[Prune] Số nodes GIỮ LẠI: ${keepNodes.size}`);
console.log(`[Prune] Số nodes XÓA: ${toRemoveNodes.length}`);

// 1. Delete removed node folders
for (const nodeFolder of toRemoveNodes) {
	const folderPath = path.join(nodesDir, nodeFolder);
	fs.rmSync(folderPath, { recursive: true, force: true });
}
console.log(`[Prune] Đã xóa ${toRemoveNodes.length} thư mục node.`);

// 2. Scan kept nodes for referenced credentials
const referencedCreds = new Set();
function scanDir(dir) {
	for (const f of fs.readdirSync(dir, { withFileTypes: true })) {
		const full = path.join(dir, f.name);
		if (f.isDirectory()) scanDir(full);
		else if (f.name.endsWith('.ts') || f.name.endsWith('.json')) {
			const content = fs.readFileSync(full, 'utf8');
			const matches = content.matchAll(
				/name:\s*['"]([a-zA-Z0-9]+(?:Api|OAuth2Api|OAuth1Api|Certificate|Token|SharedKey|Account|Key))['"]/g,
			);
			for (const m of matches) referencedCreds.add(m[1].toLowerCase());
		}
	}
}

for (const k of keepNodes) {
	const p = path.join(nodesDir, k);
	if (fs.existsSync(p)) scanDir(p);
}

// 3. Find and delete credentials of removed nodes
const credFiles = fs.readdirSync(credsDir).filter((f) => f.endsWith('.credentials.ts'));
const toKeepCreds = new Set();
const toRemoveCreds = new Set();

for (const f of credFiles) {
	const content = fs.readFileSync(path.join(credsDir, f), 'utf8');
	const match = content.match(/name\s*=\s*['"]([^'"]+)['"]/);
	const credName = match ? match[1].toLowerCase() : null;

	const isGeneric =
		f.startsWith('Http') ||
		f.startsWith('OAuth') ||
		f.startsWith('Custom') ||
		f.startsWith('Certificate') ||
		f.startsWith('Azure') ||
		f.startsWith('Microsoft') ||
		f.startsWith('Google') ||
		f.startsWith('S3') ||
		f.startsWith('Ftp') ||
		f.startsWith('Ssh') ||
		f.startsWith('Imap') ||
		f.startsWith('Aws');

	let matchesKeepNode = false;
	for (const k of keepNodes) {
		if (f.toLowerCase().startsWith(k.toLowerCase())) {
			matchesKeepNode = true;
			break;
		}
	}

	if (isGeneric || matchesKeepNode || (credName && referencedCreds.has(credName))) {
		toKeepCreds.add(f);
	} else {
		toRemoveCreds.add(f);
		fs.rmSync(path.join(credsDir, f), { force: true });
	}
}
console.log(`[Prune] Số credentials GIỮ LẠI: ${toKeepCreds.size}`);
console.log(`[Prune] Đã xóa ${toRemoveCreds.size} file credentials.`);

// 4. Update packages/nodes-base/package.json
pkg.n8n.nodes = pkg.n8n.nodes.filter((entry) => {
	const folder = entry.split('/')[2];
	return keepNodes.has(folder);
});

pkg.n8n.credentials = pkg.n8n.credentials.filter((entry) => {
	const filename = entry.replace('dist/credentials/', '').replace('.js', '.ts');
	return toKeepCreds.has(filename);
});

fs.writeFileSync(pkgPath, JSON.stringify(pkg, null, 2) + '\n');
console.log(`[Prune] Đã cập nhật package.json: còn ${pkg.n8n.nodes.length} nodes và ${pkg.n8n.credentials.length} credentials.`);

// 5. Clean dist to remove old compiled outputs
const distDir = path.join(rootDir, 'packages/nodes-base/dist');
if (fs.existsSync(distDir)) {
	fs.rmSync(distDir, { recursive: true, force: true });
	console.log('[Prune] Đã xóa dist cũ của nodes-base để chuẩn bị build lại sạch.');
}

console.log('[Prune] Hoàn tất pruning thành công!');
