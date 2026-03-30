const API = '/api/v1';

const app = {
    state: {
        breeds: [],
        selectedBreed: null,
        searchQuery: '',
        formSubBreeds: [],
        editMode: false,
        deleteTarget: null,
        deletedBreedBackup: null,
    },

    async init() {
        await this.fetchBreeds();
        this.fetchStats();
        document.getElementById('search').addEventListener('input', (e) => {
            this.state.searchQuery = e.target.value;
            this.renderBreedList();
        });
        document.getElementById('sub-breed-input').addEventListener('keydown', (e) => {
            if (e.key === 'Enter') {
                e.preventDefault();
                this.addSubBreedToForm();
            }
        });
        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape') {
                this.closeModal();
                this.closeDeleteModal();
            }
        });
    },

    // API calls
    async fetchBreeds() {
        try {
            const res = await fetch(`${API}/breeds?sort=asc`);
            const data = await res.json();
            this.state.breeds = data.breeds || [];
            this.renderBreedList();
        } catch (err) {
            this.toast('Failed to load breeds', 'error');
        }
    },

    async fetchStats() {
        try {
            const res = await fetch(`${API}/stats`);
            const data = await res.json();
            document.getElementById('stats').innerHTML =
                `<span>${data.breeds} breeds</span><span>${data.subBreeds} sub-breeds</span>`;
        } catch (err) { /* silent */ }
    },

    async createBreed(name, subBreeds) {
        const res = await fetch(`${API}/breeds`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name, subBreeds }),
        });
        if (!res.ok) {
            const data = await res.json();
            throw new Error(data.error?.message || 'Failed to create breed');
        }
        return res.json();
    },

    async updateBreed(name, subBreeds) {
        const res = await fetch(`${API}/breeds/${name}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ subBreeds }),
        });
        if (!res.ok) {
            const data = await res.json();
            throw new Error(data.error?.message || 'Failed to update breed');
        }
        return res.json();
    },

    async deleteBreed(name) {
        const res = await fetch(`${API}/breeds/${name}`, { method: 'DELETE' });
        if (!res.ok) {
            const data = await res.json();
            throw new Error(data.error?.message || 'Failed to delete breed');
        }
    },

    async addSubBreedAPI(breed, subBreed) {
        const res = await fetch(`${API}/breeds/${breed}/sub-breeds`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ subBreed }),
        });
        if (!res.ok) {
            const data = await res.json();
            throw new Error(data.error?.message || 'Failed to add sub-breed');
        }
        return res.json();
    },

    async deleteSubBreedAPI(breed, sub) {
        const res = await fetch(`${API}/breeds/${breed}/sub-breeds/${sub}`, { method: 'DELETE' });
        if (!res.ok) {
            const data = await res.json();
            throw new Error(data.error?.message || 'Failed to delete sub-breed');
        }
    },

    // Rendering
    renderBreedList() {
        const list = document.getElementById('breed-list');
        const query = this.state.searchQuery.toLowerCase();
        const filtered = this.state.breeds.filter(b =>
            b.name.includes(query)
        );

        if (filtered.length === 0) {
            list.innerHTML = '<div class="empty-state"><p>No breeds found</p></div>';
            return;
        }

        list.innerHTML = filtered.map(breed => {
            const isActive = this.state.selectedBreed === breed.name ? 'active' : '';
            const name = query
                ? breed.name.replace(new RegExp(`(${this.escapeRegex(query)})`, 'gi'), '<mark>$1</mark>')
                : breed.name;
            const subCount = breed.subBreeds?.length || 0;

            return `<div class="breed-card ${isActive}" onclick="app.selectBreed('${breed.name}')">
                <span class="breed-name">${name}</span>
                ${subCount > 0 ? `<span class="sub-count">${subCount} sub-breed${subCount > 1 ? 's' : ''}</span>` : ''}
            </div>`;
        }).join('');
    },

    renderBreedDetail(breed) {
        const detail = document.getElementById('breed-detail');
        if (!breed) {
            detail.innerHTML = '<div class="empty-state"><p>Select a breed to view details</p></div>';
            return;
        }

        const subs = breed.subBreeds || [];
        detail.innerHTML = `
            <div class="detail-header">
                <h2>${breed.name}</h2>
                <div class="detail-actions">
                    <button class="btn btn-secondary btn-small" onclick="app.openEditModal('${breed.name}')">Edit</button>
                    <button class="btn btn-danger btn-small" onclick="app.openDeleteModal('${breed.name}')">Delete</button>
                </div>
            </div>
            <div id="dog-image-container">
                <div class="dog-image-placeholder">Loading image...</div>
            </div>
            <div class="sub-breeds-section">
                <h3>Sub-breeds (${subs.length})</h3>
                ${subs.length > 0
                    ? `<div class="sub-breed-list">
                        ${subs.map(s => `<span class="sub-breed-chip">${s}
                            <span class="remove-sub" onclick="app.removeSubBreed('${breed.name}', '${s}')">&times;</span>
                        </span>`).join('')}
                    </div>`
                    : '<p class="no-sub-breeds">No sub-breeds</p>'
                }
                <div class="add-sub-inline">
                    <input type="text" id="inline-sub-input" placeholder="Add sub-breed..."
                           onkeydown="if(event.key==='Enter'){event.preventDefault();app.addSubBreedInline('${breed.name}')}">
                    <button class="btn btn-primary btn-small" onclick="app.addSubBreedInline('${breed.name}')">Add</button>
                </div>
            </div>
        `;

        this.loadDogImage(breed.name);
    },

    async loadDogImage(breedName) {
        const container = document.getElementById('dog-image-container');
        try {
            const res = await fetch(`https://dog.ceo/api/breed/${breedName}/images/random`);
            const data = await res.json();
            if (data.status === 'success') {
                container.innerHTML = `<img class="dog-image" src="${data.message}" alt="${breedName}" onerror="this.parentElement.innerHTML='<div class=\\'dog-image-placeholder\\'>No image available</div>'">`;
            } else {
                container.innerHTML = '<div class="dog-image-placeholder">No image available</div>';
            }
        } catch {
            container.innerHTML = '<div class="dog-image-placeholder">No image available</div>';
        }
    },

    // Actions
    async selectBreed(name) {
        this.state.selectedBreed = name;
        this.renderBreedList();
        const breed = this.state.breeds.find(b => b.name === name);
        this.renderBreedDetail(breed);
    },

    openCreateModal() {
        this.state.editMode = false;
        this.state.formSubBreeds = [];
        document.getElementById('modal-title').textContent = 'Add New Breed';
        document.getElementById('modal-submit').textContent = 'Create';
        document.getElementById('breed-name').value = '';
        document.getElementById('breed-name').disabled = false;
        document.getElementById('sub-breed-input').value = '';
        document.getElementById('sub-breed-chips').innerHTML = '';
        document.getElementById('modal-overlay').classList.add('active');
    },

    openEditModal(name) {
        const breed = this.state.breeds.find(b => b.name === name);
        if (!breed) return;

        this.state.editMode = true;
        this.state.formSubBreeds = [...(breed.subBreeds || [])];
        document.getElementById('modal-title').textContent = `Edit ${name}`;
        document.getElementById('modal-submit').textContent = 'Save';
        document.getElementById('breed-name').value = name;
        document.getElementById('breed-name').disabled = true;
        document.getElementById('sub-breed-input').value = '';
        this.renderFormChips();
        document.getElementById('modal-overlay').classList.add('active');
    },

    closeModal() {
        document.getElementById('modal-overlay').classList.remove('active');
    },

    openDeleteModal(name) {
        this.state.deleteTarget = name;
        document.getElementById('delete-message').textContent = `Are you sure you want to delete "${name}"?`;
        document.getElementById('delete-modal').classList.add('active');
    },

    closeDeleteModal() {
        document.getElementById('delete-modal').classList.remove('active');
        this.state.deleteTarget = null;
    },

    addSubBreedToForm() {
        const input = document.getElementById('sub-breed-input');
        const val = input.value.trim().toLowerCase();
        if (!val || !/^[a-z]+$/.test(val)) return;
        if (this.state.formSubBreeds.includes(val)) {
            this.toast('Sub-breed already added', 'error');
            return;
        }
        this.state.formSubBreeds.push(val);
        input.value = '';
        this.renderFormChips();
    },

    removeFormChip(index) {
        this.state.formSubBreeds.splice(index, 1);
        this.renderFormChips();
    },

    renderFormChips() {
        const container = document.getElementById('sub-breed-chips');
        container.innerHTML = this.state.formSubBreeds.map((s, i) =>
            `<span class="sub-breed-chip">${s}
                <span class="remove-sub" onclick="app.removeFormChip(${i})">&times;</span>
            </span>`
        ).join('');
    },

    async handleFormSubmit(e) {
        e.preventDefault();
        const name = document.getElementById('breed-name').value.trim().toLowerCase();
        const subBreeds = [...this.state.formSubBreeds];

        try {
            if (this.state.editMode) {
                await this.updateBreed(name, subBreeds);
                this.toast(`Updated ${name}`, 'success');
            } else {
                await this.createBreed(name, subBreeds);
                this.toast(`Created ${name}`, 'success');
            }
            this.closeModal();
            await this.fetchBreeds();
            this.fetchStats();
            this.selectBreed(name);
        } catch (err) {
            this.toast(err.message, 'error');
        }
    },

    async confirmDelete() {
        const name = this.state.deleteTarget;
        if (!name) return;

        // Backup for undo
        const breed = this.state.breeds.find(b => b.name === name);
        const backup = breed ? { name: breed.name, subBreeds: [...(breed.subBreeds || [])] } : null;

        try {
            await this.deleteBreed(name);
            this.closeDeleteModal();

            if (this.state.selectedBreed === name) {
                this.state.selectedBreed = null;
                this.renderBreedDetail(null);
            }

            await this.fetchBreeds();
            this.fetchStats();

            // Show undo toast
            if (backup) {
                this.state.deletedBreedBackup = backup;
                this.toastWithUndo(`Deleted ${name}`, () => this.undoDelete());
            } else {
                this.toast(`Deleted ${name}`, 'success');
            }
        } catch (err) {
            this.toast(err.message, 'error');
        }
    },

    async undoDelete() {
        const backup = this.state.deletedBreedBackup;
        if (!backup) return;
        this.state.deletedBreedBackup = null;

        try {
            await this.createBreed(backup.name, backup.subBreeds);
            await this.fetchBreeds();
            this.fetchStats();
            this.selectBreed(backup.name);
            this.toast(`Restored ${backup.name}`, 'success');
        } catch (err) {
            this.toast(`Failed to restore: ${err.message}`, 'error');
        }
    },

    async addSubBreedInline(breedName) {
        const input = document.getElementById('inline-sub-input');
        const val = input.value.trim().toLowerCase();
        if (!val || !/^[a-z]+$/.test(val)) {
            this.toast('Sub-breed name must contain only letters', 'error');
            return;
        }

        try {
            await this.addSubBreedAPI(breedName, val);
            input.value = '';
            await this.fetchBreeds();
            this.fetchStats();
            this.selectBreed(breedName);
            this.toast(`Added sub-breed "${val}"`, 'success');
        } catch (err) {
            this.toast(err.message, 'error');
        }
    },

    async removeSubBreed(breedName, sub) {
        try {
            await this.deleteSubBreedAPI(breedName, sub);
            await this.fetchBreeds();
            this.fetchStats();
            this.selectBreed(breedName);
            this.toast(`Removed sub-breed "${sub}"`, 'success');
        } catch (err) {
            this.toast(err.message, 'error');
        }
    },

    // Toast notifications
    toast(message, type = 'success') {
        const container = document.getElementById('toast-container');
        const toast = document.createElement('div');
        toast.className = `toast ${type}`;
        toast.textContent = message;
        container.appendChild(toast);
        setTimeout(() => {
            toast.style.animation = 'fadeOut 0.3s ease forwards';
            setTimeout(() => toast.remove(), 300);
        }, 3000);
    },

    toastWithUndo(message, undoFn) {
        const container = document.getElementById('toast-container');
        const toast = document.createElement('div');
        toast.className = 'toast';
        toast.innerHTML = `${message} <button class="undo-btn" id="undo-btn">Undo</button>`;
        container.appendChild(toast);

        const undoBtn = toast.querySelector('#undo-btn');
        undoBtn.addEventListener('click', () => {
            toast.remove();
            undoFn();
        });

        setTimeout(() => {
            toast.style.animation = 'fadeOut 0.3s ease forwards';
            setTimeout(() => toast.remove(), 300);
        }, 5000);
    },

    escapeRegex(str) {
        return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    },
};

document.addEventListener('DOMContentLoaded', () => app.init());
