async function loadUsers() {
    try {
        const data = await api.getUsers();
        const tbody = document.getElementById('user-table-body');
        tbody.innerHTML = '';

        data.users.forEach(user => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td class="px-6 py-4">${user.name}</td>
                <td class="px-6 py-4 font-mono">${user.keycode}</td>
                <td class="px-6 py-4">
                    <span class="px-2 py-1 rounded text-sm ${user.succeeded ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}">
                        ${user.succeeded ? 'Active' : 'Inactive'}
                    </span>
                </td>
                <td class="px-6 py-4 text-right space-x-2">
                    <button onclick="handleToggle('${user.keycode}', ${user.succeeded})" class="text-blue-600 hover:underline">
                        ${user.succeeded ? 'Deactivate' : 'Activate'}
                    </button>
                    <button onclick="handleDelete('${user.keycode}')" class="text-red-600 hover:underline">Delete</button>
                </td>
            `;
            tbody.appendChild(row);
        });
    } catch (err) {
        console.error("Error loading users:", err);
    }
}

async function handleToggle(keycode, currentStatus) {
    await api.toggleUserStatus(keycode, currentStatus);
    loadUsers();
}

async function handleDelete(keycode) {
    if (confirm('Are you sure?')) {
        await api.deleteUser(keycode);
        loadUsers();
    }
}

function openUserModal() { document.getElementById('user-modal').classList.remove('hidden'); }
function closeUserModal() { document.getElementById('user-modal').classList.add('hidden'); }

async function submitUser() {
    const name = document.getElementById('new-user-name').value;
    const keycode = document.getElementById('new-user-keycode').value;

    try {
        await api.createUser(name, keycode);
        closeUserModal();
        loadUsers();
    } catch (err) {
        alert(err.error || "Failed to create user");
    }
}