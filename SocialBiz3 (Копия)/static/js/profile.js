(function() {
    let profileContent, statButtons, resizeHandler = null;

    /* Применяет masonry-раскладку ко ВСЕМ .profile-masonry и .profile-pins-grid */
    function computeMasonryLayout(grid) {
        if (!grid) return;
        const container = grid.parentElement;
        const gap = parseFloat(getComputedStyle(grid).columnGap) || 16;
        const minColWidth = 250;
        const cols = Math.max(1, Math.floor((container.clientWidth + gap) / (minColWidth + gap)));
        grid.style.columnCount = cols;
    }

    function handleResize() {
        document.querySelectorAll('.profile-masonry, .profile-pins-grid').forEach(computeMasonryLayout);
    }

    function loadProfileFeed(name) {
        fetch(`profile-feeds/profile-${name}.html`)
            .then(r => r.text())
            .then(html => {
                profileContent.innerHTML = html;
                /* Всегда пересчитываем masonry, если есть сетки */
                const masonryGrids = document.querySelectorAll('.profile-masonry, .profile-pins-grid');
                if (masonryGrids.length > 0) {
                    masonryGrids.forEach(computeMasonryLayout);
                    window.addEventListener('resize', handleResize);
                } else {
                    window.removeEventListener('resize', handleResize);
                }
            })
            .catch(err => console.error(err));
    }

    function init() {
        profileContent = document.getElementById('profile-content');
        statButtons = document.querySelectorAll('.stat-btn');
        if (!profileContent || !statButtons.length) return;

        statButtons.forEach(b => b.addEventListener('click', function() {
            statButtons.forEach(x => x.classList.remove('stat-btn--active'));
            this.classList.add('stat-btn--active');
            loadProfileFeed(this.dataset.stat);
        }));

        const active = document.querySelector('.stat-btn--active') || statButtons[0];
        loadProfileFeed(active.dataset.stat);
    }

    init();
    window.initProfile = init;
})();