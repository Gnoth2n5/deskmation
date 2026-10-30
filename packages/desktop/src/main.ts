import { app, BrowserWindow, Menu, Tray, nativeImage, shell, dialog, session } from 'electron';
import path from 'path';
import fs from 'fs';
import net from 'net';
import http from 'http';
import { fork, ChildProcess } from 'child_process';

// Cực kỳ quan trọng: Bỏ qua proxy cho cửa sổ Electron để không bị chặn kết nối nội bộ 127.0.0.1
app.commandLine.appendSwitch('no-proxy-server');

// Tắt hardware acceleration trên Linux/WSL để tránh lỗi GPU và lag giao diện
if (process.platform === 'linux') {
	app.disableHardwareAcceleration();
	app.commandLine.appendSwitch('disable-gpu');
}

let mainWindow: BrowserWindow | null = null;
let tray: Tray | null = null;
let n8nProcess: ChildProcess | null = null;
let isQuitting = false;
let n8nPort = 5678;

const DEFAULT_PORT = 5678;

/**
 * Tìm cổng còn trống (ưu tiên port 5678 mặc định)
 */
function findFreePort(startPort: number): Promise<number> {
	return new Promise((resolve) => {
		const server = net.createServer();
		server.listen(startPort, '127.0.0.1', () => {
			server.once('close', () => resolve(startPort));
			server.close();
		});
		server.on('error', () => {
			// Nếu cổng bận, tìm một cổng bất kỳ ngẫu nhiên trống
			const fallbackServer = net.createServer();
			fallbackServer.listen(0, '127.0.0.1', () => {
				const address = fallbackServer.address() as net.AddressInfo;
				const port = address.port;
				fallbackServer.once('close', () => resolve(port));
				fallbackServer.close();
			});
		});
	});
}

/**
 * Kiểm tra xem giao diện frontend n8n đã được mount và sẵn sàng phục vụ chưa
 * Chỉ trả về true khi GET / trả về 200 OK (tránh lỗi Cannot GET / do mount muộn)
 */
function checkServerHealth(port: number): Promise<boolean> {
	return new Promise((resolve) => {
		const req = http.get(
			{
				hostname: '127.0.0.1',
				port,
				path: '/',
				headers: { Accept: 'text/html' },
				timeout: 1000,
			},
			(res) => {
				resolve(res.statusCode === 200);
			},
		);
		req.on('error', () => resolve(false));
		req.on('timeout', () => {
			req.destroy();
			resolve(false);
		});
	});
}

/**
 * Chờ backend n8n khởi động hoàn tất
 */
async function waitForServer(port: number, maxAttempts = 120): Promise<boolean> {
	for (let i = 0; i < maxAttempts; i++) {
		const isHealthy = await checkServerHealth(port);
		if (isHealthy) return true;
		await new Promise((r) => setTimeout(r, 500));
	}
	return false;
}

/**
 * Xác định đường dẫn chạy backend n8n
 */
function resolveN8nBinaryPath(): string {
	// 1. Kiểm tra môi trường dev (monorepo)
	const devPath = path.resolve(__dirname, '../../cli/bin/n8n');
	if (fs.existsSync(devPath)) {
		return devPath;
	}

	// 2. Kiểm tra trong node_modules (production / packaged)
	const prodPath = path.resolve(__dirname, '../node_modules/n8n/bin/n8n');
	if (fs.existsSync(prodPath)) {
		return prodPath;
	}

	// 3. Fallback resourcesPath của Electron
	const packagedPath = path.join(process.resourcesPath, 'n8n/bin/n8n');
	if (fs.existsSync(packagedPath)) {
		return packagedPath;
	}

	return devPath;
}

/**
 * Khởi động tiến trình con chạy n8n
 */
async function startN8nBackend(port: number): Promise<void> {
	n8nPort = port;
	const n8nBin = resolveN8nBinaryPath();
	const userDataPath = path.join(app.getPath('userData'), 'n8n_data');

	if (!fs.existsSync(userDataPath)) {
		fs.mkdirSync(userDataPath, { recursive: true });
	}

	console.log(`[Desktop] Khởi động n8n từ: ${n8nBin}`);
	console.log(`[Desktop] Cổng chạy: ${port}`);
	console.log(`[Desktop] Thư mục dữ liệu: ${userDataPath}`);

	const env = {
		...process.env,
		ELECTRON_RUN_AS_NODE: '1',
		N8N_PORT: String(port),
		N8N_LISTEN_ADDRESS: '127.0.0.1',
		N8N_USER_FOLDER: userDataPath,
		DB_TYPE: 'sqlite',
		EXECUTIONS_MODE: 'regular',
		N8N_EXPRESSION_ENGINE: 'legacy',
		N8N_SECURE_COOKIE: 'false',
		N8N_DESKTOP_AUTO_LOGIN: 'true',
		N8N_RUNNERS_BROKER_PORT: String(port + 1),
		N8N_LOG_LEVEL: 'debug',
		N8N_DIAGNOSTICS_ENABLED: 'false',
		N8N_PERSONALIZATION_ENABLED: 'false',
		N8N_DYNAMIC_BANNERS_ENABLED: 'false',
		N8N_HIRING_BANNER_ENABLED: 'false',
		N8N_VERSION_NOTIFICATIONS_ENABLED: 'false',
		N8N_ENFORCE_SETTINGS_FILE_PERMISSIONS: 'false',
		N8N_EDITOR_BASE_URL: `http://127.0.0.1:${port}/`,
		N8N_WEBHOOK_URL: `http://127.0.0.1:${port}/`,
		WEBHOOK_URL: `http://127.0.0.1:${port}/`,
		N8N_TEMPLATES_ENABLED: 'false',
		N8N_UNVERIFIED_PACKAGES_ENABLED: 'true',
	};

	n8nProcess = fork(n8nBin, ['start'], {
		env,
		stdio: 'pipe',
	});

	n8nProcess.stdout?.on('data', (data) => {
		console.log(`[n8n core] ${data.toString().trim()}`);
	});

	n8nProcess.stderr?.on('data', (data) => {
		console.error(`[n8n error] ${data.toString().trim()}`);
	});

	n8nProcess.on('exit', (code, signal) => {
		console.log(`[n8n core] Đã dừng với code: ${code}, signal: ${signal}`);
	});
}

/**
 * Tạo cửa sổ giao diện chính
 */
function createMainWindow(): void {
	mainWindow = new BrowserWindow({
		width: 1366,
		height: 860,
		minWidth: 1024,
		minHeight: 700,
		title: 'Deskmation',
		backgroundColor: '#12151e',
		show: false,
		webPreferences: {
			preload: path.join(__dirname, 'preload.js'),
			nodeIntegration: false,
			contextIsolation: true,
			sandbox: false,
		},
	});

	// Hiện cửa sổ khi đã sẵn sàng
	mainWindow.once('ready-to-show', () => {
		mainWindow?.show();
		// Chỉ tự động mở DevTools nếu người dùng bật biến môi trường DESKTOP_DEVTOOLS=true
		if (process.env.DESKTOP_DEVTOOLS === 'true') {
			mainWindow?.webContents.openDevTools({ mode: 'right' });
		}
	});

	// Phím tắt F12 hoặc Ctrl+Shift+I để bật/tắt DevTools khi cần kiểm tra
	mainWindow.webContents.on('before-input-event', (event, input) => {
		if (input.type === 'keyDown') {
			if (
				input.key === 'F12' ||
				(input.control && input.shift && input.key.toLowerCase() === 'i')
			) {
				mainWindow?.webContents.toggleDevTools();
				event.preventDefault();
			}
		}
	});

	// Chuyển console log từ frontend ra terminal khi có biến môi trường DESKTOP_DEBUG=true
	if (process.env.DESKTOP_DEBUG === 'true') {
		mainWindow.webContents.on('console-message', (_event, level, message) => {
			console.log(`[Frontend Console] ${message}`);
		});
	}

	// Khi bấm nút X, ẩn xuống System Tray thay vì thoát ứng dụng hoàn toàn
	mainWindow.on('close', (event) => {
		if (!isQuitting) {
			event.preventDefault();
			mainWindow?.hide();
		}
	});

	// Tự động tải lại nếu trang chưa sẵn sàng
	mainWindow.webContents.on('did-fail-load', () => {
		setTimeout(() => {
			if (mainWindow && !mainWindow.isDestroyed() && n8nPort) {
				mainWindow.loadURL(`http://127.0.0.1:${n8nPort}`);
			}
		}, 1000);
	});

	// Mở external links bằng trình duyệt mặc định của hệ điều hành
	mainWindow.webContents.setWindowOpenHandler(({ url }) => {
		if (url.startsWith('http:') || url.startsWith('https:')) {
			// Nếu link không phải nội bộ n8n localhost thì mở qua browser bên ngoài
			if (!url.includes(`127.0.0.1:${n8nPort}`) && !url.includes(`localhost:${n8nPort}`)) {
				shell.openExternal(url);
				return { action: 'deny' };
			}
		}
		return { action: 'allow' };
	});

	// Tải trang Splash screen trước
	const splashPath = path.join(__dirname, '../src/splash.html');
	if (fs.existsSync(splashPath)) {
		mainWindow.loadFile(splashPath);
	} else {
		mainWindow.loadFile(path.join(__dirname, 'splash.html'));
	}
}

/**
 * Tạo System Tray dưới thanh taskbar
 */
function createSystemTray(): void {
	// Tạo icon mặc định 16x16 pixel trong suốt nếu chưa có file icon
	const icon = nativeImage.createEmpty();
	tray = new Tray(icon);
	tray.setToolTip('Deskmation - Desktop Automation');

	const contextMenu = Menu.buildFromTemplate([
		{
			label: 'Mở Deskmation',
			click: () => {
				mainWindow?.show();
				mainWindow?.focus();
			},
		},
		{
			label: 'Mở thư mục dữ liệu (AppData)',
			click: () => {
				const userDataPath = path.join(app.getPath('userData'), 'n8n_data');
				shell.openPath(userDataPath);
			},
		},
		{
			label: 'Bật / Tắt DevTools (F12)',
			click: () => {
				mainWindow?.webContents.toggleDevTools();
			},
		},
		{
			label: 'Khởi động lại Server n8n',
			click: async () => {
				if (n8nProcess) {
					n8nProcess.kill();
				}
				createMainWindow();
				await startN8nBackend(n8nPort);
				await waitForServer(n8nPort);
				mainWindow?.loadURL(`http://127.0.0.1:${n8nPort}`);
			},
		},
		{ type: 'separator' },
		{
			label: 'Thoát Deskmation',
			click: () => {
				isQuitting = true;
				app.quit();
			},
		},
	]);

	tray.setContextMenu(contextMenu);
	tray.on('double-click', () => {
		mainWindow?.show();
		mainWindow?.focus();
	});
}

/**
 * Đảm bảo chỉ có 1 instance của app được chạy cùng lúc
 */
const gotTheLock = app.requestSingleInstanceLock();
if (!gotTheLock) {
	app.quit();
} else {
	app.on('second-instance', () => {
		if (mainWindow) {
			if (mainWindow.isMinimized()) mainWindow.restore();
			mainWindow.show();
			mainWindow.focus();
		}
	});

	app.whenReady().then(async () => {
		createMainWindow();
		createSystemTray();

		try {
			const freePort = await findFreePort(DEFAULT_PORT);
			await startN8nBackend(freePort);

			const isReady = await waitForServer(freePort);
			if (isReady && mainWindow) {
				console.log(`[Desktop] Server đã sẵn sàng. Điều hướng tới http://127.0.0.1:${freePort}`);
				mainWindow.loadURL(`http://127.0.0.1:${freePort}`);
			} else {
				dialog.showErrorBox(
					'Lỗi khởi động',
					'Không thể khởi động lõi n8n trong thời gian chờ. Vui lòng kiểm tra lại log.',
				);
			}
		} catch (err) {
			console.error('[Desktop] Lỗi khi khởi động:', err);
		}
	});

	const cleanShutdown = () => {
		isQuitting = true;
		if (n8nProcess) {
			console.log('[Desktop] Đang dừng tiến trình n8n backend...');
			try {
				n8nProcess.kill('SIGTERM');
			} catch {}
			n8nProcess = null;
		}
	};

	app.on('before-quit', cleanShutdown);
	process.on('SIGINT', () => {
		cleanShutdown();
		process.exit(0);
	});
	process.on('SIGTERM', () => {
		cleanShutdown();
		process.exit(0);
	});

	app.on('activate', () => {
		if (BrowserWindow.getAllWindows().length === 0) {
			createMainWindow();
		} else {
			mainWindow?.show();
		}
	});
}
