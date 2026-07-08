import { render, screen } from '@testing-library/svelte';
import { describe, it, expect, beforeAll } from 'vitest';
import App from './App.svelte';

beforeAll(() => {
	window.runtime = {
		EventsOnMultiple: () => {},
		EventsOff: () => {}
	};
});

describe('App Component', () => {
	it('renders the sidebar navigation', () => {
		render(App);
		
		// Wait, the App currently uses dummy mocks via App.js
		// The sidebar should contain "Mappings" and the top bar should contain "History"
		expect(screen.getByText('Active Mappings')).toBeInTheDocument();
		expect(screen.getByText('History')).toBeInTheDocument();
	});
});
