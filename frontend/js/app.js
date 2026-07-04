const API_BASE = '/api';

let hosts = [];
let hostStats = {}; // Кэш статистики для каждого хоста
let hostStatus = {}; // Кэш статуса для каждого хоста
let currentHostId = null;

document.addEventListener('DOMContentLoaded', () => {
    loadHosts();
    setupFormHandler();
});

async function loadHosts() {
    try {
        const response = await fetch(`${API_BASE}/hosts`);
        if (!response.ok) throw new Error('Failed to load hosts');
        
        hosts = await response.json();

        if (!hosts || !Array.isArray(hosts)) {
            hosts = [];
        }

        // Загружаем статистику и статус для всех хостов
        for (const host of hosts) {
            await loadHostStats(host.id);
            await loadHostStatus(host.id);
        }

        renderHosts();
    } catch (error) {
        console.error('Error loading hosts:', error);
        showError('Не удалось загрузить список сайтов');
    }
}

async function loadHostStats(hostId) {
    try {
        const response = await fetch(`${API_BASE}/hosts/${hostId}/stats`);
        if (response.ok) {
            const data = await response.json();
            hostStats[hostId] = data.stats;
        } else {
            hostStats[hostId] = { daily: 0, weekly: 0, monthly: 0, yearly: 0 };
        }
    } catch (error) {
        console.error(`Error loading stats for host ${hostId}:`, error);
        hostStats[hostId] = { daily: 0, weekly: 0, monthly: 0, yearly: 0 };
    }
}

async function loadHostStatus(hostId) {
    try {
        const response = await fetch(`${API_BASE}/hosts/${hostId}/stats`);
        if (response.ok) {
            const data = await response.json();
            if (data.recent_statuses && data.recent_statuses.length > 0) {
                const lastStatus = data.recent_statuses[0];
                hostStatus[hostId] = lastStatus.status ? 'up' : 'down';
            } else {
                hostStatus[hostId] = 'checking';
            }
        } else {
            hostStatus[hostId] = 'checking';
        }
    } catch (error) {
        console.error(`Error loading status for host ${hostId}:`, error);
        hostStatus[hostId] = 'checking';
    }
}

function renderHosts() {
    const container = document.getElementById('hostsList');

    if (!hosts || hosts.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <h3>Нет сайтов для мониторинга</h3>
                <p>Добавьте первый сайт, чтобы начать мониторинг</p>
            </div>
        `;
        return;
    }

    container.innerHTML = hosts.map(host => `
        <div class="host-card ${host.is_active ? 'active' : 'inactive'}">
            <div class="host-header">
                <div>
                    <div class="host-name">${escapeHtml(host.name)}</div>
                    <div class="host-url">${escapeHtml(host.url)}</div>
                </div>
                <div class="host-status ${getRecentStatusClass(host.id)}">
                    ${getStatusIcon(host.id)} ${getStatusText(host.id)}
                </div>
            </div>

            <div class="host-stats">
                <div class="stat-item">
                    <div class="stat-label">Сегодня</div>
                    <div class="stat-value ${getStatClass(host.id, 'daily')}">${getStatValue(host.id, 'daily')}%</div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">Неделя</div>
                    <div class="stat-value ${getStatClass(host.id, 'weekly')}">${getStatValue(host.id, 'weekly')}%</div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">Месяц</div>
                    <div class="stat-value ${getStatClass(host.id, 'monthly')}">${getStatValue(host.id, 'monthly')}%</div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">Год</div>
                    <div class="stat-value ${getStatClass(host.id, 'yearly')}">${getStatValue(host.id, 'yearly')}%</div>
                </div>
            </div>

            <div class="host-actions">
                <button class="btn btn-primary btn-sm" onclick="showHostDetails(${host.id})">
                    Детали
                </button>
                <button class="btn btn-secondary btn-sm" onclick="openEditModal(${host.id})">
                    Редактировать
                </button>
                <button class="btn btn-danger btn-sm" onclick="deleteHost(${host.id})">
                    Удалить
                </button>
            </div>
        </div>
    `).join('');
}

// Синхронная функция для получения значения статистики
function getStatValue(hostId, period) {
    const stats = hostStats[hostId];
    if (!stats || stats[period] === undefined) {
        return '0.0';
    }
    return stats[period].toFixed(1);
}

function getStatClass(hostId, period) {
    const value = parseFloat(getStatValue(hostId, period));
    if (value >= 99) return 'good';
    if (value >= 95) return 'warning';
    return 'bad';
}

// Синхронные функции для статуса (используют кэш)
function getRecentStatusClass(hostId) {
    const status = hostStatus[hostId] || 'checking';
    if (status === 'up') return 'status-up';
    if (status === 'down') return 'status-down';
    return 'status-checking';
}

function getStatusIcon(hostId) {
    const status = hostStatus[hostId] || 'checking';
    if (status === 'up') return '✅';
    if (status === 'down') return '❌';
    return '⏳';
}

function getStatusText(hostId) {
    const status = hostStatus[hostId] || 'checking';
    if (status === 'up') return 'Доступен';
    if (status === 'down') return 'Недоступен';
    return 'Проверка...';
}

async function showHostDetails(hostId) {
    currentHostId = hostId;
    const host = hosts.find(h => h.id === hostId);

    if (!host) return;

    document.getElementById('detailsTitle').textContent = host.name;

    const [statsResponse, incidentsResponse] = await Promise.all([
        fetch(`${API_BASE}/hosts/${hostId}/stats`),
        fetch(`${API_BASE}/hosts/${hostId}/incidents`)
    ]);

    const statsData = await statsResponse.json();
    const incidents = await incidentsResponse.json();

    const recentStatuses = statsData.recent_statuses || [];
    const incidentsList = incidents || [];

    const content = `
        <div class="details-header">
            <div class="host-name">${escapeHtml(host.name)}</div>
            <div class="details-url">${escapeHtml(host.url)}</div>
            <div style="margin-top: 10px; color: #718096;">
                Интервал проверки: ${host.check_interval} сек.
            </div>
        </div>

        <div class="stats-overview">
            <div class="stat-item">
                <div class="stat-label">Сегодня</div>
                <div class="stat-value ${getStatClass(hostId, 'daily')}">${getStatValue(hostId, 'daily')}%</div>
            </div>
            <div class="stat-item">
                <div class="stat-label">Неделя</div>
                <div class="stat-value ${getStatClass(hostId, 'weekly')}">${getStatValue(hostId, 'weekly')}%</div>
            </div>
            <div class="stat-item">
                <div class="stat-label">Месяц</div>
                <div class="stat-value ${getStatClass(hostId, 'monthly')}">${getStatValue(hostId, 'monthly')}%</div>
            </div>
            <div class="stat-item">
                <div class="stat-label">Год</div>
                <div class="stat-value ${getStatClass(hostId, 'yearly')}">${getStatValue(hostId, 'yearly')}%</div>
            </div>
        </div>

        <div class="recent-statuses">
            <h3>Последние проверки</h3>
            <table class="status-table">
                <thead>
                    <tr>
                        <th>Время</th>
                        <th>Статус</th>
                        <th>Код</th>
                        <th>Время ответа</th>
                    </tr>
                </thead>
                <tbody>
                    ${recentStatuses.slice(0, 20).map(status => `
                        <tr>
                            <td>${formatDate(status.checked_at)}</td>
                            <td>${status.status ? '✅' : '❌'}</td>
                            <td>${status.status_code || '-'}</td>
                            <td>${status.response_time} мс</td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        </div>

        <div class="incidents-list">
            <h3>Инциденты (${incidentsList.length})</h3>
            ${incidentsList.length === 0 ? '<p>Нет инцидентов</p>' : `
                <table class="incidents-table">
                    <thead>
                        <tr>
                            <th>Начало</th>
                            <th>Конец</th>
                            <th>Длительность</th>
                            <th>Ошибка</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${incidentsList.slice(0, 50).map(incident => `
                            <tr>
                                <td>${formatDate(incident.started_at)}</td>
                                <td>${incident.ended_at ? formatDate(incident.ended_at) : '<span style="color: #e53e3e;">Активен</span>'}</td>
                                <td>${formatDuration(incident.duration)}</td>
                                <td>${escapeHtml(incident.message || 'HTTP ' + incident.status_code)}</td>
                            </tr>
                        `).join('')}
                    </tbody>
                </table>
            `}
        </div>
    `;

    document.getElementById('detailsContent').innerHTML = content;
    document.getElementById('detailsModal').classList.add('active');
}

function openAddModal() {
    document.getElementById('modalTitle').textContent = 'Добавить сайт';
    document.getElementById('hostForm').reset();
    document.getElementById('hostId').value = '';
    document.getElementById('hostModal').classList.add('active');
}

function openEditModal(hostId) {
    const host = hosts.find(h => h.id === hostId);
    if (!host) return;
    
    document.getElementById('modalTitle').textContent = 'Редактировать сайт';
    document.getElementById('hostId').value = host.id;
    document.getElementById('hostName').value = host.name;
    document.getElementById('hostUrl').value = host.url;
    document.getElementById('checkInterval').value = host.check_interval;
    document.getElementById('isActive').checked = host.is_active;
    document.getElementById('hostModal').classList.add('active');
}

function closeModal() {
    document.getElementById('hostModal').classList.remove('active');
}

function closeDetailsModal() {
    document.getElementById('detailsModal').classList.remove('active');
    currentHostId = null;
}

function setupFormHandler() {
    document.getElementById('hostForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const hostId = document.getElementById('hostId').value;
        const hostData = {
            name: document.getElementById('hostName').value,
            url: document.getElementById('hostUrl').value,
            check_interval: parseInt(document.getElementById('checkInterval').value),
            is_active: document.getElementById('isActive').checked,
        };
        
        try {
            if (hostId) {
                const response = await fetch(`${API_BASE}/hosts/${hostId}`, {
                    method: 'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(hostData),
                });
                
                if (!response.ok) throw new Error('Failed to update host');
            } else {
                const response = await fetch(`${API_BASE}/hosts`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(hostData),
                });
                
                if (!response.ok) throw new Error('Failed to create host');
            }
            
            closeModal();
            loadHosts();
        } catch (error) {
            console.error('Error saving host:', error);
            showError('Не удалось сохранить сайт');
        }
    });
}

async function deleteHost(hostId) {
    if (!confirm('Вы уверены, что хотите удалить этот сайт?')) return;
    
    try {
        const response = await fetch(`${API_BASE}/hosts/${hostId}`, {
            method: 'DELETE',
        });
        
        if (!response.ok) throw new Error('Failed to delete host');
        
        loadHosts();
    } catch (error) {
        console.error('Error deleting host:', error);
        showError('Не удалось удалить сайт');
    }
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatDate(dateString) {
    if (!dateString) return '-';  // ✅ Обработка null/undefined
    if (dateString === null) return '-';

    try {
        const date = new Date(dateString);
        if (isNaN(date.getTime())) return '-';  // ✅ Проверка на невалидную дату
        return date.toLocaleString('ru-RU');
    } catch (e) {
        return '-';
    }
}

function formatDuration(seconds) {
    if (!seconds) return '-';
    if (seconds < 60) return `${seconds} сек`;
    if (seconds < 3600) return `${Math.floor(seconds / 60)} мин`;
    return `${Math.floor(seconds / 3600)} ч ${Math.floor((seconds % 3600) / 60)} мин`;
}

function showError(message) {
    alert(message);
}

// Обновление каждые 30 секунд
setInterval(() => {
    if (currentHostId) {
        showHostDetails(currentHostId);
    }
    loadHosts(); // Обновляет кэш статусов и статистики
}, 30000);