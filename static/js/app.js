const confettiColors = ['#facc15', '#fb923c', '#4f43d8', '#38bdf8', '#f472b6'];

function spawnStarConfetti(btn) {
    const rect = btn.getBoundingClientRect();
    const cx = rect.left + rect.width / 2;
    const cy = rect.top + rect.height / 2;

    for (let i = 0; i < 10; i++) {
        const dot = document.createElement('span');
        dot.className = 'star-confetti';
        const angle = (Math.PI * 2 * i) / 10 + (Math.random() - 0.5) * 0.4;
        const dist = 22 + Math.random() * 16;

        dot.style.left = cx + 'px';
        dot.style.top = cy + 'px';
        dot.style.backgroundColor = confettiColors[i % confettiColors.length];
        dot.style.setProperty('--dx', Math.cos(angle) * dist + 'px');
        dot.style.setProperty('--dy', Math.sin(angle) * dist + 'px');

        document.body.appendChild(dot);
        dot.addEventListener('animationend', () => dot.remove());
    }
}

function updateActiveNav(urlStr) {
    const url = new URL(urlStr, location.origin);
    const path = url.pathname;
    const currentFilter = url.searchParams.get('filter') || 'all';

    document.querySelectorAll('.navigation a').forEach(link => {
        const linkPath = new URL(link.href).pathname;
        link.classList.toggle('activ', linkPath === path);
    });

    document.querySelectorAll('.tasks-type a').forEach(link => {
        const linkFilter = new URL(link.href).searchParams.get('filter');
        link.classList.toggle('active', linkFilter === currentFilter);
    });
}

function initContentHandlers() {
    if (window.lucide) {
        lucide.createIcons();
    }

    const modal = document.getElementById('task-modal');
    const form = document.getElementById('task-form');
    const modalTitle = document.getElementById('modal-title');
    const submitBtn = document.getElementById('m-submit');

    // Мобильный бургер
    const burger = document.getElementById('burger');
    const sidebar = document.querySelector('.sidebar');
    const overlay = document.getElementById('overlay');
    if (burger && sidebar && overlay) {
        burger.addEventListener('click', () => {
            sidebar.classList.toggle('open');
            overlay.classList.toggle('open');
        });
    }

    // Кнопки "+ Добавить задачу" (ПК и мобильный плюсик)
    document.querySelectorAll('#open-modal, .btn-mobile').forEach(btn => {
        btn.addEventListener('click', () => {
            if (!modal || !form) return;
            form.reset();
            form.action = '/api/tasks';
            modalTitle.textContent = 'Новая задача';
            submitBtn.textContent = 'Добавить задачу';
            modal.showModal();
        });
    });

    // Кнопки редактирования (карандаш)
    document.querySelectorAll('.redact').forEach(btn => {
        btn.addEventListener('click', () => {
            if (!modal || !form) return;
            form.action = '/api/tasks/' + btn.dataset.id + '/edit';
            modalTitle.textContent = 'Редактировать задачу';
            submitBtn.textContent = 'Сохранить';
            document.getElementById('m-title').value = btn.dataset.title;
            document.getElementById('m-important').checked = btn.dataset.important === 'true';
            modal.showModal();
        });
    });

    // Звёздочка + конфетти
    document.querySelectorAll('.important-form').forEach(starForm => {
        starForm.addEventListener('submit', e => {
            e.preventDefault();
            const btn = starForm.querySelector('.star');
            const willBeActive = !btn.classList.contains('active');

            btn.classList.toggle('active');

            if (willBeActive) {
                btn.classList.remove('animate');
                void btn.offsetWidth;
                btn.classList.add('animate');
                spawnStarConfetti(btn);
            } else if (location.pathname === '/api/importantTasks') {
                const card = starForm.closest('.task');
                card.classList.add('removing');
                setTimeout(() => card.remove(), 250);
            }

            fetch(starForm.action, {
                method: 'POST',
                redirect: 'manual',
                body: new URLSearchParams(new FormData(starForm))
            });
        });
    });

    // Чекбокс выполнения
    document.querySelectorAll('.task .checkbox').forEach(checkbox => {
    checkbox.addEventListener('change', async () => {
        const doneForm = checkbox.closest('form');

        await fetch(doneForm.action, {
            method: 'POST',
            redirect: 'manual',
            body: new URLSearchParams(new FormData(doneForm))
        });

        await navigateSPA(location.href, false);
    });
});

    // Удаление задачи
    document.querySelectorAll('.delete-form').forEach(delForm => {
        delForm.addEventListener('submit', e => {
            e.preventDefault();
            const taskCard = delForm.closest('.task');
            taskCard.classList.add('removing');
            setTimeout(() => taskCard.remove(), 250);

            fetch(delForm.action, {
                method: 'POST',
                redirect: 'manual',
                body: new URLSearchParams(new FormData(delForm))
            });
        });
    });
}

// SPA-навигация (подмена только <main class="content">)
async function navigateSPA(url, pushState = true) {
    try {
        const res = await fetch(url);
        if (!res.ok) {
            location.href = url;
            return;
        }

        const html = await res.text();
        const doc = new DOMParser().parseFromString(html, 'text/html');
        const newMain = doc.querySelector('main.content');
        const currentMain = document.querySelector('main.content');

        if (!newMain || !currentMain) {
            location.href = url;
            return;
        }

        currentMain.innerHTML = newMain.innerHTML;
        document.title = doc.title;

        if (pushState) {
            history.pushState(null, '', url);
        }

        document.querySelector('.sidebar')?.classList.remove('open');
        document.getElementById('overlay')?.classList.remove('open');

        updateActiveNav(url);
        initContentHandlers();
    } catch (err) {
        location.href = url;
    }
}

// Перехват кликов по ссылкам навигации и фильтров
document.addEventListener('click', e => {
    const link = e.target.closest('.navigation a, .tasks-type a');
    if (!link) return;
    if (link.getAttribute('href') === '#') return;

    e.preventDefault();
    navigateSPA(link.href, true);
});

// Поддержка кнопок "Назад" и "Вперёд"
window.addEventListener('popstate', () => {
    navigateSPA(location.href, false);
});

// Закрытие модального окна и оверлея
document.getElementById('close-modal')?.addEventListener('click', () => {
    document.getElementById('task-modal').close();
});
document.getElementById('cancel-modal')?.addEventListener('click', () => {
    document.getElementById('task-modal').close();
});
document.getElementById('overlay')?.addEventListener('click', () => {
    document.querySelector('.sidebar')?.classList.remove('open');
    document.getElementById('overlay')?.classList.remove('open');
});

// Инициализация при первой загрузке страницы
updateActiveNav(location.href);
initContentHandlers();