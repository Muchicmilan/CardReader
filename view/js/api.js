const API_BASE = "/api";

const api = {
    async getUsers() {
        const res = await fetch(`${API_BASE}/users/all`);
        return res.json();
    },
    async createUser(name, keycode) {
        const res = await fetch(`${API_BASE}/users/create`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, keycode })
        });
        if (!res.ok) throw await res.json();
        return res.json();
    },
    async deleteUser(keycode) {
        // Napomena: tvoja ruta u Go je "/delete:keycode" bez kose crte
        return fetch(`${API_BASE}/users/delete/${keycode}`, { method: 'DELETE' });
    },
    async toggleUserStatus(keycode, isActive) {
        const action = isActive ? 'deactivate' : 'activate';
        return fetch(`${API_BASE}/users/${action}${keycode}`, { method: 'PATCH' });
    },
    async getReadings(limit = 50) {
        const res = await fetch(`${API_BASE}/readings?limit=${limit}`);
        return res.json();
    },
    listenForEvents(onMessage) {
        const eventSource = new EventSource(`${API_BASE}/events`);

        eventSource.onmessage = (event) => {
            if (event.data === 'refresh') {
                onMessage();
            }
        };

        eventSource.addEventListener('ping', (e) =>{
            console.log("Keep alive received");
        });

        eventSource.onerror = () => {
            console.log("SSE connection lost. Reconnecting...");
        }
        return eventSource;
    }
};