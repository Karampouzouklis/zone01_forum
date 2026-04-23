document.addEventListener('DOMContentLoaded', () => {
    initReactions();
});

// ── REACTIONS ──────────────────────────────────────────────
// Handles like/dislike buttons without full page reload.
// Expects buttons with data attributes:
//   data-type    = "post" | "comment"
//   data-id      = target id
//   data-value   = "1" (like) | "-1" (dislike)
function initReactions() {
    document.querySelectorAll('.reaction-btn').forEach(btn => {
        // Click: submit reaction
        btn.addEventListener('click', async () => {
            const type  = btn.dataset.type;
            const id    = btn.dataset.id;
            const value = btn.dataset.value;

            try {
                const res = await fetch(`/react/${type}`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
                    body: `id=${id}&value=${value}`,
                });

                if (res.status === 401) {
                    window.location.href = '/login';
                    return;
                }

                if (!res.ok) return;

                const data = await res.json();
                updateReactionUI(type, id, data.likes, data.dislikes, data.userReaction);
                // Invalidate cached users so next hover re-fetches
                delete btn._reactionUsersCache;

            } catch (err) {
                console.error('reaction error:', err);
            }
        });

        // Hover: show who reacted
        let hoverTimer = null;
        btn.addEventListener('mouseenter', () => {
            hoverTimer = setTimeout(() => showReactionTooltip(btn), 300);
        });
        btn.addEventListener('mouseleave', () => {
            clearTimeout(hoverTimer);
            hideReactionTooltip(btn);
        });
    });
}

async function showReactionTooltip(btn) {
    const type  = btn.dataset.type;
    const id    = btn.dataset.id;
    const value = btn.dataset.value;

    let tooltip = btn.querySelector('.reaction-tooltip');
    if (!tooltip) {
        tooltip = document.createElement('div');
        tooltip.className = 'reaction-tooltip';
        btn.appendChild(tooltip);
    }

    // Use cache if available
    if (btn._reactionUsersCache !== undefined) {
        renderTooltip(tooltip, btn._reactionUsersCache);
        tooltip.classList.add('visible');
        return;
    }

    try {
        const res = await fetch(`/react/users?type=${type}&id=${id}&value=${value}`);
        if (!res.ok) return;
        const users = await res.json();
        btn._reactionUsersCache = users;
        renderTooltip(tooltip, users);
        tooltip.classList.add('visible');
    } catch {
        // ignore
    }
}

function renderTooltip(tooltip, users) {
    if (!users || users.length === 0) {
        tooltip.innerHTML = '<div class="reaction-tooltip-empty">Κανείς ακόμα</div>';
        return;
    }
    tooltip.innerHTML = users
        .map(u => `<div class="reaction-tooltip-item">${escapeHtml(u)}</div>`)
        .join('');
}

function hideReactionTooltip(btn) {
    const tooltip = btn.querySelector('.reaction-tooltip');
    if (tooltip) tooltip.classList.remove('visible');
}

function escapeHtml(s) {
    return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}

// Updates the like/dislike counts and active state for a target.
function updateReactionUI(type, id, likes, dislikes, userReaction) {
    const container = document.querySelector(`[data-reaction-target="${type}-${id}"]`);
    if (!container) return;

    const likeBtn    = container.querySelector('[data-value="1"]');
    const dislikeBtn = container.querySelector('[data-value="-1"]');

    if (likeBtn) {
        likeBtn.querySelector('.count').textContent = likes;
        likeBtn.classList.toggle('liked', userReaction === 1);
    }
    if (dislikeBtn) {
        dislikeBtn.querySelector('.count').textContent = dislikes;
        dislikeBtn.classList.toggle('disliked', userReaction === -1);
    }
}

// ── NOTIFICATIONS (SSE) ────────────────────────────────────
document.addEventListener('DOMContentLoaded', () => {
    const countEl = document.getElementById('notif-count');
    if (!countEl) return; // not logged in

    let unread = 0;

    const es = new EventSource('/notifications/stream');

    es.onmessage = (e) => {
        let data;
        try { data = JSON.parse(e.data); } catch { data = parseInt(e.data); }

        if (typeof data === 'number') {
            unread = data;
        } else {
            unread++;
            showToast(data);
        }
        countEl.textContent = unread > 0 ? `(${unread})` : '';
    };

    es.onerror = () => { /* let the browser reconnect automatically */ };
});

// Polling fallback: fetch unread count periodically and when page becomes visible.
async function fetchUnreadCount(countEl) {
    try {
        const res = await fetch('/notifications/count', { credentials: 'same-origin' });
        if (!res.ok) return;
        const j = await res.json();
        if (typeof j.unread === 'number') {
            countEl.textContent = j.unread > 0 ? `(${j.unread})` : '';
        }
    } catch (err) {
        // ignore network errors, SSE is primary
    }
}

// Start polling when the DOM is ready (but only if notif-count exists).
document.addEventListener('DOMContentLoaded', () => {
    const countEl = document.getElementById('notif-count');
    if (!countEl) return;

    // Run a fetch on visibilitychange when the page becomes visible
    document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible') fetchUnreadCount(countEl);
    });

    // Periodic polling every 30 seconds as a fallback
    setInterval(() => fetchUnreadCount(countEl), 30 * 1000);
    // One immediate fetch to ensure sync if SSE missed the initial event
    fetchUnreadCount(countEl);
});

function showToast(n) {
    const msgs = {
        like_post:            `${n.actor} liked your post "${n.postTitle}"`,
        dislike_post:         `${n.actor} disliked your post "${n.postTitle}"`,
        comment:              `${n.actor} commented on "${n.postTitle}"`,
        like_comment:         `${n.actor} liked your comment`,
        dislike_comment:      `${n.actor} disliked your comment`,
        mod_request_approved: `Your moderator request was approved`,
        mod_request_rejected: `Your moderator request was rejected`,
        mod_promoted:         `You have been promoted to moderator`,
        mod_demoted:          `You have been demoted to regular user`,
        report_reply:         `Admin replied to your report`,
        mod_request:          `${n.actor} requested moderator role`,
        new_report:           `${n.actor} filed a new report`,
    };
    const msg = msgs[n.type] || 'New notification';

    const toast = document.createElement('div');
    toast.className = 'toast';
    toast.textContent = msg;
    document.body.appendChild(toast);
    setTimeout(() => toast.remove(), 4000);
}
