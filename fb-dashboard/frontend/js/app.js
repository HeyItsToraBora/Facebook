// Facebook Pages Management Dashboard - Frontend Application

const API_BASE = '/api';

// State
let currentTab = 'dashboard';
let accounts = [];
let pages = [];
let posts = [];
let tasks = [];
let currentPage = 1;
let currentLimit = 20;

// DOM Elements
const sidebar = document.getElementById('sidebar');
const mainContent = document.getElementById('mainContent');
const menuToggle = document.getElementById('menuToggle');
const navItems = document.querySelectorAll('.nav-item');
const tabContents = document.querySelectorAll('.tab-content');

// Initialize
document.addEventListener('DOMContentLoaded', () => {
    initSidebar();
    initTabs();
    initModals();
    initForms();
    loadDashboard();
    loadAccounts();
    loadPages();
    loadPosts();
    loadTasks();
});

// Sidebar Toggle
function initSidebar() {
    menuToggle.addEventListener('click', () => {
        sidebar.classList.toggle('open');
    });

    // Close sidebar on mobile when clicking outside
    document.addEventListener('click', (e) => {
        if (window.innerWidth <= 1024) {
            if (!sidebar.contains(e.target) && !menuToggle.contains(e.target)) {
                sidebar.classList.remove('open');
            }
        }
    });
}

// Tab Navigation
function initTabs() {
    navItems.forEach(item => {
        item.addEventListener('click', (e) => {
            e.preventDefault();
            const tab = item.dataset.tab;
            switchTab(tab);
            
            // Close sidebar on mobile
            if (window.innerWidth <= 1024) {
                sidebar.classList.remove('open');
            }
        });
    });
}

function switchTab(tab) {
    currentTab = tab;
    
    navItems.forEach(item => {
        item.classList.toggle('active', item.dataset.tab === tab);
    });
    
    tabContents.forEach(content => {
        content.classList.toggle('active', content.id === `tab-${tab}`);
    });
    
    // Load data for tab if needed
    switch(tab) {
        case 'dashboard':
            loadDashboard();
            break;
        case 'accounts':
            loadAccounts();
            break;
        case 'pages':
            loadPages();
            break;
        case 'posts':
            loadPosts();
            break;
        case 'tasks':
            loadTasks();
            break;
    }
}

// Modal Management
function initModals() {
    // Close modal on overlay click
    document.querySelectorAll('.modal').forEach(modal => {
        modal.addEventListener('click', (e) => {
            if (e.target === modal) {
                closeModal(modal.id);
            }
        });
    });
    
    // Close modal on Escape key
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape') {
            document.querySelectorAll('.modal.active').forEach(modal => {
                closeModal(modal.id);
            });
        }
    });
}

function openModal(modalId) {
    document.getElementById(modalId).classList.add('active');
    document.body.style.overflow = 'hidden';
}

function closeModal(modalId) {
    document.getElementById(modalId).classList.remove('active');
    document.body.style.overflow = '';
    
    // Reset forms
    const form = document.getElementById(modalId).querySelector('form');
    if (form) form.reset();
}

// Form Initialization
function initForms() {
    // Account Form
    document.getElementById('accountForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await saveAccount();
    });
    
    // Page Form
    document.getElementById('pageForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await savePage();
    });
    
    // Task Form
    document.getElementById('taskForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        await createTask();
    });
    
    // Total reactions change
    document.getElementById('totalReactions').addEventListener('input', updateDistributionSummary);
}

// API Helper
async function apiRequest(endpoint, options = {}) {
    const url = `${API_BASE}${endpoint}`;
    const defaultOptions = {
        headers: {
            'Content-Type': 'application/json',
        },
    };
    
    const response = await fetch(url, { ...defaultOptions, ...options });
    const data = await response.json();
    
    if (!response.ok) {
        throw new Error(data.error || 'Request failed');
    }
    
    return data;
}

// Toast Notifications
function showToast(message, type = 'info') {
    const container = document.getElementById('toastContainer') || createToastContainer();
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    
    const icons = {
        success: 'fa-check-circle',
        error: 'fa-times-circle',
        warning: 'fa-exclamation-triangle',
        info: 'fa-info-circle',
    };
    
    toast.innerHTML = `
        <i class="fas toast-icon ${icons[type]}"></i>
        <span class="toast-message">${message}</span>
        <button class="toast-close" onclick="this.parentElement.remove()"><i class="fas fa-times"></i></button>
    `;
    
    container.appendChild(toast);
    
    setTimeout(() => {
        toast.style.animation = 'slideInRight 0.3s ease reverse';
        setTimeout(() => toast.remove(), 300);
    }, 5000);
}

function createToastContainer() {
    const container = document.createElement('div');
    container.id = 'toastContainer';
    container.className = 'toast-container';
    document.body.appendChild(container);
    return container;
}

// ==================== DASHBOARD ====================
async function loadDashboard() {
    try {
        const stats = await apiRequest('/dashboard/stats');
        updateDashboardStats(stats);
    } catch (error) {
        console.error('Failed to load dashboard:', error);
        showToast('Failed to load dashboard', 'error');
    }
}

function updateDashboardStats(stats) {
    document.getElementById('statTotalAccounts').textContent = stats.total_accounts;
    document.getElementById('statActiveAccounts').textContent = stats.active_accounts;
    document.getElementById('statTotalPages').textContent = stats.total_pages;
    document.getElementById('statTotalPosts').textContent = stats.total_posts;
    document.getElementById('statTotalTasks').textContent = stats.total_tasks;
    document.getElementById('statRunningTasks').textContent = stats.running_tasks;
    document.getElementById('statCompletedTasks').textContent = stats.completed_tasks;
    document.getElementById('statTotalReactions').textContent = stats.total_reactions_done.toLocaleString();
}

// ==================== ACCOUNTS ====================
async function loadAccounts(page = 1) {
    currentPage = page;
    try {
        const response = await apiRequest(`/accounts?page=${page}&limit=${currentLimit}`);
        accounts = response.data;
        renderAccountsTable(accounts);
        renderPagination('accountsPagination', response.total, response.page, response.total_pages, loadAccounts);
    } catch (error) {
        console.error('Failed to load accounts:', error);
        showToast('Failed to load accounts', 'error');
    }
}

function renderAccountsTable(accounts) {
    const tbody = document.querySelector('#accountsTable tbody');
    tbody.innerHTML = accounts.map(account => `
        <tr>
            <td>${escapeHtml(account.email)}</td>
            <td><span class="badge badge-${account.status}">${account.status}</span></td>
            <td>${escapeHtml(account.proxy || '-')}</td>
            <td>${account.last_login ? formatDate(account.last_login) : 'Never'}</td>
            <td>${account.login_count}</td>
            <td>
                <div class="action-buttons">
                    <button class="action-btn" onclick="editAccount('${account.id}')" title="Edit"><i class="fas fa-edit"></i></button>
                    <button class="action-btn" onclick="validateAccount('${account.id}')" title="Validate"><i class="fas fa-check"></i></button>
                    <button class="action-btn danger" onclick="deleteAccount('${account.id}')" title="Delete"><i class="fas fa-trash"></i></button>
                </div>
            </td>
        </tr>
    `).join('');
}

function openAccountModal(account = null) {
    const modal = document.getElementById('accountModal');
    const form = document.getElementById('accountForm');
    form.reset();
    
    if (account) {
        document.getElementById('accountModalTitle').textContent = 'Edit Account';
        document.getElementById('accountId').value = account.id;
        document.getElementById('accountEmail').value = account.email;
        document.getElementById('accountUserAgent').value = account.user_agent || '';
        document.getElementById('accountProxy').value = account.proxy || '';
        document.getElementById('accountPassword').removeAttribute('required');
    } else {
        document.getElementById('accountModalTitle').textContent = 'Add Account';
        document.getElementById('accountId').value = '';
        document.getElementById('accountPassword').setAttribute('required', '');
    }
    
    openModal('accountModal');
}

async function saveAccount() {
    const id = document.getElementById('accountId').value;
    const data = {
        email: document.getElementById('accountEmail').value,
        password: document.getElementById('accountPassword').value,
        user_agent: document.getElementById('accountUserAgent').value,
        proxy: document.getElementById('accountProxy').value,
    };
    
    try {
        if (id) {
            await apiRequest(`/accounts/${id}`, {
                method: 'PUT',
                body: JSON.stringify(data),
            });
            showToast('Account updated successfully', 'success');
        } else {
            await apiRequest('/accounts', {
                method: 'POST',
                body: JSON.stringify(data),
            });
            showToast('Account created successfully', 'success');
        }
        
        closeModal('accountModal');
        loadAccounts(currentPage);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

async function validateAccount(id) {
    try {
        await apiRequest(`/accounts/${id}/validate`, { method: 'POST' });
        showToast('Account validated successfully', 'success');
        loadAccounts(currentPage);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

async function deleteAccount(id) {
    if (!confirm('Are you sure you want to delete this account?')) return;
    
    try {
        await apiRequest(`/accounts/${id}`, { method: 'DELETE' });
        showToast('Account deleted successfully', 'success');
        loadAccounts(currentPage);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

// ==================== PAGES ====================
async function loadPages(page = 1) {
    currentPage = page;
    try {
        const response = await apiRequest(`/pages?page=${page}&limit=${currentLimit}`);
        pages = response.data;
        renderPagesTable(pages);
        renderPagination('pagesPagination', response.total, response.page, response.total_pages, loadPages);
        
        // Update page filter in posts tab
        updatePageFilter(pages);
    } catch (error) {
        console.error('Failed to load pages:', error);
        showToast('Failed to load pages', 'error');
    }
}

function renderPagesTable(pages) {
    const tbody = document.querySelector('#pagesTable tbody');
    tbody.innerHTML = pages.map(page => `
        <tr>
            <td>${escapeHtml(page.name)}</td>
            <td>${escapeHtml(page.page_id)}</td>
            <td><a href="${escapeHtml(page.url)}" target="_blank">${escapeHtml(page.url)}</a></td>
            <td>${escapeHtml(page.category || '-')}</td>
            <td>${page.followers_count.toLocaleString()}</td>
            <td><span class="badge badge-${page.status}">${page.status}</span></td>
            <td>
                <div class="action-buttons">
                    <button class="action-btn" onclick="fetchPosts('${page.id}')" title="Fetch Posts"><i class="fas fa-download"></i></button>
                    <button class="action-btn danger" onclick="deletePage('${page.id}')" title="Delete"><i class="fas fa-trash"></i></button>
                </div>
            </td>
        </tr>
    `).join('');
}

function updatePageFilter(pages) {
    const select = document.getElementById('pageFilter');
    const currentValue = select.value;
    select.innerHTML = '<option value="">All Pages</option>' + 
        pages.map(p => `<option value="${p.id}">${escapeHtml(p.name)}</option>`).join('');
    select.value = currentValue;
}

function openPageModal(page = null) {
    const modal = document.getElementById('pageModal');
    const form = document.getElementById('pageForm');
    form.reset();
    
    if (page) {
        document.getElementById('pageModalTitle').textContent = 'Edit Page';
        document.getElementById('pageId').value = page.id;
        document.getElementById('pageUrl').value = page.url;
        document.getElementById('pageName').value = page.name;
        document.getElementById('pageAccessToken').value = page.access_token || '';
        document.getElementById('pageCategory').value = page.category || '';
    } else {
        document.getElementById('pageModalTitle').textContent = 'Add Page';
        document.getElementById('pageId').value = '';
    }
    
    openModal('pageModal');
}

async function savePage() {
    const id = document.getElementById('pageId').value;
    const data = {
        page_id: extractPageIdFromUrl(document.getElementById('pageUrl').value),
        name: document.getElementById('pageName').value,
        url: document.getElementById('pageUrl').value,
        access_token: document.getElementById('pageAccessToken').value,
        category: document.getElementById('pageCategory').value,
    };
    
    try {
        if (id) {
            await apiRequest(`/pages/${id}`, {
                method: 'PUT',
                body: JSON.stringify(data),
            });
            showToast('Page updated successfully', 'success');
        } else {
            await apiRequest('/pages', {
                method: 'POST',
                body: JSON.stringify(data),
            });
            showToast('Page created successfully', 'success');
        }
        
        closeModal('pageModal');
        loadPages(currentPage);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

async function fetchPosts(pageId) {
    try {
        showToast('Fetching posts...', 'info');
        const result = await apiRequest(`/pages/${pageId}/fetch-posts`, { method: 'POST' });
        showToast(`Fetched ${result.count} posts`, 'success');
        loadPosts(1);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

async function deletePage(id) {
    if (!confirm('Are you sure you want to delete this page?')) return;
    
    try {
        await apiRequest(`/pages/${id}`, { method: 'DELETE' });
        showToast('Page deleted successfully', 'success');
        loadPages(currentPage);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

function extractPageIdFromUrl(url) {
    const patterns = [
        /facebook\.com\/([^/?]+)/,
        /fb\.com\/([^/?]+)/,
        /facebook\.com\/profile\.php\?id=(\d+)/,
        /facebook\.com\/pages\/[^/]+\/(\d+)/,
    ];
    
    for (const pattern of patterns) {
        const match = url.match(pattern);
        if (match) return match[1];
    }
    return url;
}

// ==================== POSTS ====================
async function loadPosts(page = 1) {
    currentPage = page;
    const pageId = document.getElementById('pageFilter').value;
    const endpoint = pageId ? `/posts/page/${pageId}` : '/posts';
    
    try {
        const response = await apiRequest(`${endpoint}?page=${page}&limit=${currentLimit}`);
        posts = response.data;
        renderPostsTable(posts);
        renderPagination('postsPagination', response.total, response.page, response.total_pages, loadPosts);
    } catch (error) {
        console.error('Failed to load posts:', error);
        showToast('Failed to load posts', 'error');
    }
}

function renderPostsTable(posts) {
    const tbody = document.querySelector('#postsTable tbody');
    tbody.innerHTML = posts.map(post => `
        <tr>
            <td>
                ${post.message ? `<div class="post-preview">${escapeHtml(post.message.substring(0, 100))}${post.message.length > 100 ? '...' : ''}</div>` : '-'}
            </td>
            <td>${escapeHtml(post.page_id)}</td>
            <td>${escapeHtml(post.message ? post.message.substring(0, 150) : post.story || '-')}${post.message && post.message.length > 150 ? '...' : ''}</td>
            <td>${escapeHtml(post.type || '-')}</td>
            <td>${getTotalReactions(post.reactions_count)}</td>
            <td>${post.comments_count}</td>
            <td>${post.shares_count}</td>
            <td>${post.created_time ? formatDate(post.created_time) : '-'}</td>
            <td>
                <div class="action-buttons">
                    <button class="action-btn" onclick="openTaskModal('${post.id}')" title="Create Task"><i class="fas fa-plus"></i></button>
                    <button class="action-btn" onclick="viewPost('${post.permalink_url}')" title="View on Facebook"><i class="fas fa-external-link-alt"></i></button>
                </div>
            </td>
        </tr>
    `).join('');
}

function getTotalReactions(reactions) {
    if (!reactions) return 0;
    const keys = ['like', 'love', 'care', 'haha', 'wow', 'sad', 'angry'];
    return keys.reduce((sum, key) => sum + (reactions[key] || 0), 0);
}

// ==================== TASKS ====================
async function loadTasks(page = 1) {
    currentPage = page;
    try {
        const response = await apiRequest(`/tasks?page=${page}&limit=${currentLimit}`);
        tasks = response.data;
        renderTasksTable(tasks);
        renderPagination('tasksPagination', response.total, response.page, response.total_pages, loadTasks);
    } catch (error) {
        console.error('Failed to load tasks:', error);
        showToast('Failed to load tasks', 'error');
    }
}

function renderTasksTable(tasks) {
    const tbody = document.querySelector('#tasksTable tbody');
    tbody.innerHTML = tasks.map(task => `
        <tr>
            <td>${escapeHtml(task.name)}</td>
            <td>${task.post ? escapeHtml(task.post.message?.substring(0, 50) || task.post.post_id) : '-'}</td>
            <td>${task.total_reactions.toLocaleString()}</td>
            <td><span class="badge badge-${task.status}">${task.status}</span></td>
            <td>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: ${task.progress}%"></div>
                </div>
                <small>${task.progress}%</small>
            </td>
            <td>
                <span style="color: var(--success)">${task.successful_reactions}</span> / 
                <span style="color: var(--danger)">${task.failed_reactions}</span>
            </td>
            <td>${formatDate(task.created_at)}</td>
            <td>
                <div class="action-buttons">
                    <button class="action-btn" onclick="viewTaskDetail('${task.id}')" title="View Details"><i class="fas fa-eye"></i></button>
                    ${task.status === 'pending' || task.status === 'stopped' ? 
                        `<button class="action-btn" onclick="startTask('${task.id}')" title="Start"><i class="fas fa-play"></i></button>` : ''}
                    ${task.status === 'running' ? 
                        `<button class="action-btn" onclick="stopTask('${task.id}')" title="Stop"><i class="fas fa-stop"></i></button>` : ''}
                    <button class="action-btn" onclick="viewTaskLogs('${task.id}')" title="View Logs"><i class="fas fa-list"></i></button>
                </div>
            </td>
        </tr>
    `).join('');
}

async function openTaskModal(postId = null) {
    // Load posts for selection
    try {
        const response = await apiRequest('/posts?page=1&limit=100');
        const postSelect = document.getElementById('taskPost');
        postSelect.innerHTML = '<option value="">Select a post</option>' +
            response.data.map(p => `<option value="${p.id}">${escapeHtml(p.message?.substring(0, 80) || p.post_id)}</option>`).join('');
        
        if (postId) postSelect.value = postId;
    } catch (error) {
        console.error('Failed to load posts:', error);
    }
    
    // Load accounts for selection
    try {
        const response = await apiRequest('/accounts?page=1&limit=100&status=active');
        const container = document.getElementById('accountSelection');
        container.innerHTML = response.data.map(account => `
            <label class="account-checkbox">
                <input type="checkbox" value="${account.id}" data-email="${escapeHtml(account.email)}">
                <span>${escapeHtml(account.email)}</span>
            </label>
        `).join('');
    } catch (error) {
        console.error('Failed to load accounts:', error);
    }
    
    // Generate reaction inputs
    generateReactionInputs();
    
    // Reset form
    document.getElementById('taskForm').reset();
    document.getElementById('totalReactions').value = 100;
    updateDistributionSummary();
    
    openModal('taskModal');
}

function generateReactionInputs() {
    const container = document.getElementById('reactionDistribution');
    const reactions = [
        { type: 'like', emoji: '👍', label: 'Like' },
        { type: 'love', emoji: '❤️', label: 'Love' },
        { type: 'care', emoji: '🤗', label: 'Care' },
        { type: 'haha', emoji: '😂', label: 'Haha' },
        { type: 'wow', emoji: '😮', label: 'Wow' },
        { type: 'sad', emoji: '😢', label: 'Sad' },
        { type: 'angry', emoji: '😡', label: 'Angry' },
    ];
    
    container.innerHTML = reactions.map((r, i) => `
        <div class="reaction-input">
            <label>
                <span class="reaction-emoji">${r.emoji}</span>
                <span>${r.label}</span>
            </label>
            <input type="number" 
                   class="reaction-percentage" 
                   data-type="${r.type}" 
                   min="0" max="100" step="0.1" 
                   value="${i === 0 ? 100 : 0}"
                   oninput="updateDistributionSummary()">
            <small>Count: <span class="reaction-count" data-type="${r.type}">0</span></small>
        </div>
    `).join('');
}

function updateDistributionSummary() {
    const totalReactions = parseInt(document.getElementById('totalReactions').value) || 0;
    const inputs = document.querySelectorAll('.reaction-percentage');
    
    let totalPercentage = 0;
    inputs.forEach(input => {
        const percentage = parseFloat(input.value) || 0;
        totalPercentage += percentage;
        
        const count = Math.round(totalReactions * percentage / 100);
        document.querySelector(`.reaction-count[data-type="${input.dataset.type}"]`).textContent = count;
    });
    
    const summary = document.querySelector('.distribution-summary');
    summary.querySelector('#distributionTotal').textContent = totalPercentage.toFixed(1);
    summary.querySelector('#distributionTarget').textContent = totalReactions;
    
    if (Math.abs(totalPercentage - 100) > 0.1) {
        summary.className = 'distribution-summary warning';
    } else {
        summary.className = 'distribution-summary success';
    }
}

async function createTask() {
    const name = document.getElementById('taskName').value;
    const postId = document.getElementById('taskPost').value;
    const totalReactions = parseInt(document.getElementById('totalReactions').value);
    
    // Get selected accounts
    const accountCheckboxes = document.querySelectorAll('#accountSelection input:checked');
    const accountIds = Array.from(accountCheckboxes).map(cb => cb.value);
    
    if (accountIds.length === 0) {
        showToast('Please select at least one account', 'warning');
        return;
    }
    
    // Get reaction configs
    const configs = [];
    document.querySelectorAll('.reaction-input').forEach(input => {
        const percentage = parseFloat(input.querySelector('.reaction-percentage').value) || 0;
        const count = Math.round(totalReactions * percentage / 100);
        if (count > 0) {
            configs.push({
                reaction_type: input.querySelector('.reaction-percentage').dataset.type,
                percentage: percentage,
                count: count,
            });
        }
    });
    
    // Adjust last config to match total exactly
    if (configs.length > 0) {
        const sum = configs.reduce((a, b) => a + b.count, 0);
        if (sum !== totalReactions) {
            configs[configs.length - 1].count += totalReactions - sum;
        }
    }
    
    const data = {
        name,
        post_id: postId,
        total_reactions: totalReactions,
        configs,
        account_ids: accountIds,
    };
    
    try {
        await apiRequest('/tasks', {
            method: 'POST',
            body: JSON.stringify(data),
        });
        
        showToast('Task created successfully', 'success');
        closeModal('taskModal');
        loadTasks(1);
        switchTab('tasks');
    } catch (error) {
        showToast(error.message, 'error');
    }
}

async function startTask(id) {
    try {
        await apiRequest(`/tasks/${id}/start`, { method: 'POST' });
        showToast('Task started', 'success');
        loadTasks(currentPage);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

async function stopTask(id) {
    try {
        await apiRequest(`/tasks/${id}/stop`, { method: 'POST' });
        showToast('Task stopped', 'success');
        loadTasks(currentPage);
    } catch (error) {
        showToast(error.message, 'error');
    }
}

async function viewTaskDetail(id) {
    try {
        const task = await apiRequest(`/tasks/${id}`);
        renderTaskDetail(task);
        openModal('taskDetailModal');
    } catch (error) {
        showToast(error.message, 'error');
    }
}

function renderTaskDetail(task) {
    document.getElementById('taskDetailTitle').textContent = task.name;
    
    const content = document.getElementById('taskDetailContent');
    content.innerHTML = `
        <div class="task-detail">
            <div class="task-detail-section">
                <h4>Basic Information</h4>
                <div class="detail-grid">
                    <div class="detail-item">
                        <span class="detail-label">Status</span>
                        <span class="detail-value"><span class="badge badge-${task.status}">${task.status}</span></span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Progress</span>
                        <span class="detail-value">${task.progress}%</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Total Reactions</span>
                        <span class="detail-value">${task.total_reactions.toLocaleString()}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Successful</span>
                        <span class="detail-value" style="color: var(--success)">${task.successful_reactions}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Failed</span>
                        <span class="detail-value" style="color: var(--danger)">${task.failed_reactions}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Created</span>
                        <span class="detail-value">${formatDate(task.created_at)}</span>
                    </div>
                    ${task.started_at ? `<div class="detail-item"><span class="detail-label">Started</span><span class="detail-value">${formatDate(task.started_at)}</span></div>` : ''}
                    ${task.completed_at ? `<div class="detail-item"><span class="detail-label">Completed</span><span class="detail-value">${formatDate(task.completed_at)}</span></div>` : ''}
                </div>
            </div>
            
            ${task.post ? `
            <div class="task-detail-section">
                <h4>Target Post</h4>
                <div class="detail-grid">
                    <div class="detail-item" style="grid-column: 1 / -1;">
                        <span class="detail-label">Message</span>
                        <span class="detail-value">${escapeHtml(task.post.message || task.post.story || 'No content')}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Type</span>
                        <span class="detail-value">${task.post.type}</span>
                    </div>
                    <div class="detail-item">
                        <span class="detail-label">Current Reactions</span>
                        <span class="detail-value">${getTotalReactions(task.post.reactions_count)}</span>
                    </div>
                </div>
            </div>
            ` : ''}
            
            <div class="task-detail-section">
                <h4>Reaction Distribution</h4>
                <div class="reaction-configs">
                    ${task.configs.map(c => `
                        <div class="reaction-badge">
                            <span class="emoji">${getReactionEmoji(c.reaction_type)}</span>
                            <span>${c.reaction_type}: ${c.count} (${c.percentage}%)</span>
                        </div>
                    `).join('')}
                </div>
            </div>
            
            <div class="task-detail-section">
                <h4>Assigned Accounts (${task.accounts?.length || 0})</h4>
                <div class="account-selection">
                    ${task.accounts?.map(a => `
                        <div class="account-checkbox">
                            <span>${escapeHtml(a.account?.email || 'Unknown')}</span>
                            <span class="badge badge-${a.status}">${a.status}</span>
                            <span>Assigned: ${a.assigned_reactions}</span>
                            <span style="color: var(--success)">Success: ${a.successful_reactions}</span>
                            <span style="color: var(--danger)">Failed: ${a.failed_reactions}</span>
                        </div>
                    `).join('') || '<p>No accounts assigned</p>'}
                </div>
            </div>
        </div>
    `;
}

function getReactionEmoji(type) {
    const emojis = {
        like: '👍',
        love: '❤️',
        care: '🤗',
        haha: '😂',
        wow: '😮',
        sad: '😢',
        angry: '😡',
    };
    return emojis[type] || '❓';
}

async function viewTaskLogs(id) {
    try {
        const response = await apiRequest(`/tasks/${id}/logs?page=1&limit=100`);
        renderLogs(response.data);
        openModal('logsModal');
    } catch (error) {
        showToast(error.message, 'error');
    }
}

function renderLogs(logs) {
    const container = document.getElementById('logsContainer');
    container.innerHTML = logs.map(log => `
        <div class="log-entry">
            <span class="log-time">${formatDate(log.created_at, true)}</span>
            <span class="log-level ${log.level}">${log.level}</span>
            <span class="log-message">${escapeHtml(log.message)}</span>
        </div>
    `).join('') || '<p style="text-align:center;color:var(--text-secondary);padding:20px;">No logs available</p>';
}

// ==================== UTILITIES ====================
function renderPagination(containerId, total, page, totalPages, loadFn) {
    const container = document.getElementById(containerId);
    if (totalPages <= 1) {
        container.innerHTML = '';
        return;
    }
    
    let html = `
        <button ${page === 1 ? 'disabled' : ''} onclick="${loadFn.name}(${page - 1})"><i class="fas fa-chevron-left"></i></button>
        <span class="page-info">Page ${page} of ${totalPages} (${total} total)</span>
        <button ${page === totalPages ? 'disabled' : ''} onclick="${loadFn.name}(${page + 1})"><i class="fas fa-chevron-right"></i></button>
    `;
    container.innerHTML = html;
}

function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatDate(dateString, includeTime = false) {
    const date = new Date(dateString);
    if (isNaN(date.getTime())) return '-';
    
    const options = {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        ...(includeTime && { hour: '2-digit', minute: '2-digit', second: '2-digit' })
    };
    return date.toLocaleDateString('en-US', options);
}

// Global functions for onclick handlers
window.openAccountModal = openAccountModal;
window.openPageModal = openPageModal;
window.openTaskModal = openTaskModal;
window.editAccount = (id) => {
    const account = accounts.find(a => a.id === id);
    if (account) openAccountModal(account);
};
window.validateAccount = validateAccount;
window.deleteAccount = deleteAccount;
window.fetchPosts = fetchPosts;
window.deletePage = deletePage;
window.viewTaskDetail = viewTaskDetail;
window.startTask = startTask;
window.stopTask = stopTask;
window.viewTaskLogs = viewTaskLogs;
window.viewPost = (url) => window.open(url, '_blank');
window.closeModal = closeModal;
window.updateDistributionSummary = updateDistributionSummary;