// static/js/home.js
// Fetches posts from gateway (/api/v1/posts) and renders an Instagram-like vertical feed.
// - Assumes gateway proxies /api/v1/posts -> post-service
// - Image URLs returned by post-service are root-relative (e.g. /images/<file>)
document.addEventListener('DOMContentLoaded', () => {
  window.PS = { posts: [], pageSize: 8, rendered: 0, loading: false };
  loadPosts().catch(err => showError(err));
  window.addEventListener('scroll', onScrollLoadMore);
});

async function loadPosts() {
  const loading = document.getElementById('loading');
  loading && (loading.textContent = 'Loading posts…');
  try {
    const res = await fetch('http://localhost:8081/items-service/api/v1/posts', {
  method: 'GET',
  mode: 'cors',
  // credentials: 'include', // enable only if you need cookies/auth
  headers: { 'Accept': 'application/json' }
});
console.log('fetch response', res.status, res.headers.get('content-type'));
    if (!res.ok) throw new Error('Failed to load posts');
    const posts = await res.json();
    // sort newest first
    posts.sort((a,b) => new Date(b.created_at) - new Date(a.created_at));
    window.PS.posts = posts;
    renderNextBatch();
  } catch (e) {
    showError(e);
  } finally {
    const loading = document.getElementById('loading');
    loading && (loading.textContent = '');
  }
}

function renderNextBatch() {
  if (!window.PS.posts) return;
  if (window.PS.rendered >= window.PS.posts.length) return;
  const start = window.PS.rendered;
  const end = Math.min(start + window.PS.pageSize, window.PS.posts.length);
  const slice = window.PS.posts.slice(start, end);
  const feed = document.getElementById('feed');
  for (const p of slice) {
    feed.appendChild(renderPostCard(p));
  }
  window.PS.rendered = end;
}

function renderPostCard(p) {
  const article = document.createElement('article');
  article.className = 'post';

  // header
  const hdr = document.createElement('div'); hdr.className = 'post-header';
  const av = document.createElement('div'); av.className = 'avatar'; av.textContent = p.author_name ? p.author_name[0].toUpperCase() : 'U';
  const meta = document.createElement('div');
  const author = document.createElement('div'); author.innerHTML = `<strong>${escapeHtml(p.author_name || 'Unknown')}</strong>`;
  const when = document.createElement('div'); when.className = 'small'; when.textContent = timeAgo(p.created_at);
  meta.appendChild(author); meta.appendChild(when);
  hdr.appendChild(av); hdr.appendChild(meta);

  // image
  const imgWrap = document.createElement('div'); imgWrap.className = 'post-img';
  if (p.image_url) {
    const img = document.createElement('img');
    img.loading = 'lazy';
    img.alt = p.title || '';
    img.src = p.image_url;
    img.addEventListener('click', () => openLightbox(p));
    imgWrap.appendChild(img);
  } else {
    imgWrap.textContent = p.title || 'No image';
  }

  // body (actions + caption)
  const body = document.createElement('div'); body.className = 'post-body';
  const actions = document.createElement('div'); actions.className = 'post-actions';
  const likeBtn = document.createElement('button'); likeBtn.className = 'icon-btn'; likeBtn.innerHTML = '❤';
  likeBtn.addEventListener('click', () => toggleLike(likeBtn));
  const commentBtn = document.createElement('button'); commentBtn.className = 'icon-btn'; commentBtn.innerHTML = '💬';
  actions.appendChild(likeBtn); actions.appendChild(commentBtn);
  body.appendChild(actions);

  const title = document.createElement('div'); title.innerHTML = `<strong>${escapeHtml(p.title || '')}</strong>`;
  body.appendChild(title);

  if (p.details) {
    const caption = document.createElement('div'); caption.className = 'caption';
    caption.textContent = p.details;
    body.appendChild(caption);
  }

  const contact = document.createElement('div'); contact.className = 'small';
  if (p.contact && (p.contact.name || p.contact.phone || p.contact.email)) {
    contact.innerHTML = `Contact: ${escapeHtml(p.contact.name || '')} ${p.contact.phone ? ' • ' + escapeHtml(p.contact.phone) : ''} ${p.contact.email ? ' • ' + escapeHtml(p.contact.email) : ''}`;
    body.appendChild(contact);
  }

  article.appendChild(hdr);
  article.appendChild(imgWrap);
  article.appendChild(body);

  return article;
}

// Simple infinite-like loader: load next batch when near bottom
function onScrollLoadMore() {
  if (window.PS.loading) return;
  const remaining = document.documentElement.scrollHeight - (window.scrollY + window.innerHeight);
  if (remaining < 600) {
    window.PS.loading = true;
    setTimeout(() => { renderNextBatch(); window.PS.loading = false; }, 300);
  }
}

function toggleLike(btn) {
  btn.classList.toggle('liked');
  btn.style.color = btn.classList.contains('liked') ? '#ef4444' : '';
}

// basic lightbox
function openLightbox(p) {
  const overlay = document.createElement('div');
  overlay.style.position = 'fixed';
  overlay.style.inset = '0';
  overlay.style.background = 'rgba(0,0,0,0.8)';
  overlay.style.display = 'flex';
  overlay.style.alignItems = 'center';
  overlay.style.justifyContent = 'center';
  overlay.style.zIndex = 9999;

  const img = document.createElement('img');
  img.src = p.image_url;
  img.style.maxWidth = '90%';
  img.style.maxHeight = '90%';
  img.style.borderRadius = '10px';
  overlay.appendChild(img);

  overlay.addEventListener('click', () => document.body.removeChild(overlay));
  document.body.appendChild(overlay);
}

function timeAgo(iso) {
  if (!iso) return '';
  const then = new Date(iso);
  const diff = Date.now() - then.getTime();
  const sec = Math.floor(diff / 1000);
  if (sec < 60) return 'just now';
  const min = Math.floor(sec / 60);
  if (min < 60) return `${min}m`;
  const hr = Math.floor(min / 60);
  if (hr < 24) return `${hr}h`;
  const days = Math.floor(hr / 24);
  return `${days}d`;
}

function showError(err) {
  const feed = document.getElementById('feed');
  feed.innerHTML = `<div class="feed-loading">Error: ${escapeHtml(err.message || String(err))}</div>`;
}

function escapeHtml(s) { return (s || '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":"&#39;"}[c])); }
