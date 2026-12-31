import { render, screen } from '@testing-library/svelte';
import { describe, it, expect, vi } from 'vitest';
import App from './App.svelte';

vi.mock('../bindings/synchronizer/app.js', () => ({
	ListCatalogs: vi.fn().mockResolvedValue([]),
	SaveCatalog: vi.fn(),
	DeleteCatalog: vi.fn(),
	DuplicateCatalog: vi.fn(),
	GetMappings: vi.fn().mockResolvedValue([]),
	SaveMapping: vi.fn(),
	DeleteMapping: vi.fn(),
	DuplicateMapping: vi.fn(),
	ReorderMappings: vi.fn(),
	ValidateMapping: vi.fn(),
	RunScan: vi.fn(),
	GetScanResults: vi.fn(),
	Sync: vi.fn(),
	CancelSync: vi.fn(),
	GetSetting: vi.fn().mockResolvedValue(''),
	SetSetting: vi.fn(),
	GetSyncLogs: vi.fn().mockResolvedValue([]),
	GetSyncLogEntries: vi.fn().mockResolvedValue([]),
	ExportSyncLogCSV: vi.fn(),
	GetVersion: vi.fn().mockResolvedValue('0.1.0-test'),
	CheckForUpdate: vi.fn().mockResolvedValue({ available: false }),
	PerformUpdate: vi.fn(),
	OpenReleasePage: vi.fn(),
	RestartApp: vi.fn(),
	SelectDirectory: vi.fn().mockResolvedValue(''),
	ExportData: vi.fn(),
	ImportData: vi.fn(),
}));

vi.mock('@wailsio/runtime', () => ({
	Events: {
		On: vi.fn(() => () => {}),
		Off: vi.fn(),
	},
}));

describe('App Component', () => {
	it('renders the sidebar navigation', () => {
		render(App);
		
		// Wait, the App currently uses dummy mocks via App.js
		// The sidebar should contain "Mappings" and the top bar should contain "History"
		expect(screen.getByText('Active Mappings')).toBeInTheDocument();
		expect(screen.getByText('History')).toBeInTheDocument();
	});
});
