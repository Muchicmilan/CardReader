let readingsTimer = null;
async function loadReadings() {
    try {
        const data = await api.getReadings();
        const tbody = document.getElementById('readings-table-body');
        tbody.innerHTML = '';

        data.readings.forEach(r => {
            const date = new Date(r.time).toLocaleString();
            const row = document.createElement('tr');
            row.className = "hover:bg-gray-50 transition-colors";
            row.innerHTML = `
                <td class="px-6 py-4 text-sm text-gray-500">${date}</td>
                <td class="px-6 py-4 font-mono">${r.keycode}</td>
                <td class="px-6 py-4 text-sm">${r.mac}</td>
                <td class="px-6 py-4">
                    <span class="${r.succeeded ? 'text-green-600' : 'text-red-600'} font-bold">
                        ${r.succeeded ? 'SUCCESS' : 'DENIED'}
                    </span>
                </td>
            `;
            tbody.appendChild(row);
        });
    } catch (err) {
        console.error("Error loading readings:", err);
    }
}
