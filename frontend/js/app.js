let eventSource = null;

function showSection(section) {
    document.getElementById('users-section').classList.add('hidden');
    document.getElementById('readings-section').classList.add('hidden');
    
    if (section === 'users') {
        document.getElementById('users-section').classList.remove('hidden');
        loadUsers();
    } else {
        document.getElementById('readings-section').classList.remove('hidden');
        loadReadings();
    }
}

// Inicijalno učitavanje
window.onload = () => {
    showSection('users');

    eventSource = api.listenForEvents(() => {
        console.log("Signal received, Refreshing...");

        const readingSection = document.getElementById('readings-section');
        if(!readingSection.classList.contains('hidden')) {
            loadReadings();
        }

        showToast("Novo ocitavanje detektovano")
    });
};

function showToast(msg) {
    const toast = document.createElement('div');
    toast.className = "fixed bottom-4 right-4 bg-indigo-600 text-white px-4 py-2 rounded shadow-lg z-50";
    toast.innerText = msg;
    document.body.appendChild(toast);
    setTimeout(() => toast.remove(), 3000);
}