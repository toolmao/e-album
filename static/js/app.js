/* ============================
   E-album - 前端交互逻辑
   垂直滑动(标题间) + 水平滑动(同标题多图) + 缩放
   ============================ */

(function () {
    'use strict';

    const photoFeed = document.getElementById('photoFeed');
    const scrollHint = document.getElementById('scrollHint');
    const modal = document.getElementById('modal');

    if (!photoFeed) return;

    // ============================
    // 分类筛选
    // ============================
    var currentFilter = '';
    var categoryPopup = document.getElementById('categoryPopup');

    window.toggleCategoryPopup = function () {
        if (!categoryPopup) return;
        categoryPopup.classList.toggle('active');
    };

    window.closeCategoryPopup = function (e) {
        if (e && e.target === categoryPopup) {
            categoryPopup.classList.remove('active');
        }
    };

    window.selectCategory = function (category) {
        currentFilter = category;
        if (categoryPopup) categoryPopup.classList.remove('active');

        var items = document.querySelectorAll('.category-popup-item');
        items.forEach(function (item) {
            var val = item.getAttribute('data-value');
            if (val == null) val = item.getAttribute('data-original');
            if (val == null) val = item.textContent;
            item.classList.toggle('active', val === (category || ''));
        });

        photoFeed.querySelectorAll('.loop-clone.filter-clone').forEach(function (el) {
            el.remove();
        });

        var slides = photoFeed.querySelectorAll('.photo-slide:not(.loop-clone)');
        var visibleCount = 0;
        slides.forEach(function (slide) {
            if (!category || slide.dataset.category === category) {
                slide.style.display = '';
                visibleCount++;
                // 重置水平轮播到第一张
                var hcEl = slide.querySelector('.h-carousel');
                if (hcEl) hGoTo(hcEl, 0);
            } else {
                slide.style.display = 'none';
            }
        });

        photoFeed.querySelectorAll('.loop-clone').forEach(function (el) {
            el.remove();
        });

        var emptyEl = document.getElementById('filterEmpty');
        if (category && visibleCount === 0) {
            emptyEl && emptyEl.classList.add('active');
        } else {
            emptyEl && emptyEl.classList.remove('active');
        }

        buildSlideArray();
        var firstRealIdx = (visibleCount >= 2) ? 1 : 0;
        goToSlide(firstRealIdx, false);
    };

    function getVisibleSlides() {
        return Array.from(photoFeed.querySelectorAll('.photo-slide:not([style*="display: none"])'))
            .filter(function (s) { return !s.classList.contains('loop-clone'); });
    }

    // ============================
    // 关于弹窗
    // ============================
    var aboutPopup = document.getElementById('aboutPopup');

    window.toggleAboutPopup = function () {
        if (!aboutPopup) return;
        aboutPopup.classList.toggle('active');
    };

    window.closeAboutPopup = function (e) {
        if (e && e.target === aboutPopup) {
            aboutPopup.classList.remove('active');
        }
    };

    // ============================
    // 语言切换弹窗
    // ============================
    var langPopup = document.getElementById('langPopup');
    var langSwitcher = document.getElementById('langSwitcher');

    window.toggleLangPopup = function () {
        if (!langPopup) return;
        langPopup.classList.toggle('active');
    };

    window.closeLangPopup = function () {
        if (langPopup) langPopup.classList.remove('active');
    };

    document.addEventListener('click', function (e) {
        if (langPopup && langPopup.classList.contains('active') &&
            !langPopup.contains(e.target) && !langSwitcher.contains(e.target)) {
            langPopup.classList.remove('active');
        }
    });

    // ============================
    // 滚动提示隐藏
    // ============================
    let hintHidden = false;
    function hideScrollHint() {
        if (!hintHidden) {
            scrollHint && scrollHint.classList.add('hidden');
            hintHidden = true;
        }
    }
    setTimeout(function () {
        var visible = getVisibleSlides();
        if (visible.length <= 1) hideScrollHint();
    }, 500);

    // ============================
    // 缩放系统（基于 .h-carousel-item 而非 .photo-slide）
    // ============================
    const MIN_SCALE = 1;
    const MAX_SCALE = 5;
    const zoomStates = new WeakMap();

    function getZoomState(item) {
        if (!zoomStates.has(item)) {
            zoomStates.set(item, { scale: 1, x: 0, y: 0 });
        }
        return zoomStates.get(item);
    }

    function applyTransform(item) {
        const state = getZoomState(item);
        const img = item.querySelector('.photo-bg img');
        if (!img) return;
        img.style.transform = 'scale(' + state.scale + ') translate(' + state.x + 'px, ' + state.y + 'px)';
        const levelEl = item.querySelector('.zoom-level');
        if (levelEl) levelEl.textContent = state.scale.toFixed(1) + 'x';
        if (state.scale > 1) {
            item.classList.add('zoomed');
        } else {
            item.classList.remove('zoomed');
            state.x = 0;
            state.y = 0;
            img.style.transform = '';
        }
    }

    function setZoom(item, newScale, originX, originY) {
        const state = getZoomState(item);
        newScale = Math.max(MIN_SCALE, Math.min(MAX_SCALE, newScale));
        if (newScale === 1) {
            state.scale = 1;
            state.x = 0;
            state.y = 0;
        } else {
            if (originX !== undefined && originY !== undefined) {
                const ratio = newScale / state.scale;
                state.x = originX - ratio * (originX - state.x);
                state.y = originY - ratio * (originY - state.y);
            }
            state.scale = newScale;
            clampPan(item);
        }
        applyTransform(item);
    }

    function clampPan(item) {
        const state = getZoomState(item);
        if (state.scale <= 1) return;
        const img = item.querySelector('.photo-bg img');
        if (!img) return;
        const iw = img.offsetWidth;
        const ih = img.offsetHeight;
        const sw = item.clientWidth;
        const sh = item.clientHeight;
        const maxX = Math.max(0, (iw * state.scale - sw) / (2 * state.scale));
        const maxY = Math.max(0, (ih * state.scale - sh) / (2 * state.scale));
        state.x = Math.max(-maxX, Math.min(maxX, state.x));
        state.y = Math.max(-maxY, Math.min(maxY, state.y));
    }

    function resetZoom(item) {
        const state = getZoomState(item);
        state.scale = 1;
        state.x = 0;
        state.y = 0;
        applyTransform(item);
    }

    window.zoomIn = function (btn) {
        const item = btn.closest('.h-carousel-item');
        if (!item) return;
        const state = getZoomState(item);
        setZoom(item, state.scale + 0.5);
    };

    window.zoomOut = function (btn) {
        const item = btn.closest('.h-carousel-item');
        if (!item) return;
        const state = getZoomState(item);
        setZoom(item, state.scale - 0.5);
    };

    window.zoomReset = function (btn) {
        const item = btn.closest('.h-carousel-item');
        if (item) resetZoom(item);
    };

    // 获取当前可见幻灯片中的当前水平轮播项
    function getCurrentItem() {
        var slide = allSlides[currentIndex];
        if (!slide) return null;
        var carousel = slide.querySelector('.h-carousel');
        if (!carousel) return slide.querySelector('.h-carousel-item');
        var idx = parseInt(carousel.dataset.currentIndex || '0', 10);
        var items = carousel.querySelectorAll('.h-carousel-item');
        return items[idx] || null;
    }

    // 获取当前幻灯片的水平轮播信息
    function getCurrentCarousel() {
        var slide = allSlides[currentIndex];
        if (!slide) return null;
        var carousel = slide.querySelector('.h-carousel');
        if (!carousel) return null;
        var items = carousel.querySelectorAll('.h-carousel-item');
        if (items.length <= 1) return null;
        return {
            el: carousel,
            wrapper: carousel.querySelector('.h-carousel-wrapper'),
            items: items,
            currentIndex: parseInt(carousel.dataset.currentIndex || '0', 10)
        };
    }

    // ============================
    // 水平轮播系统（modulo 循环，无克隆）
    // ============================
    function hGoTo(carousel, index) {
        var items = carousel.querySelectorAll('.h-carousel-item');
        var n = items.length;
        if (n < 2) return;

        var wrapped = ((index % n) + n) % n;
        var isWrap = (index < 0 || index >= n);

        carousel.dataset.currentIndex = wrapped;
        var w = carousel.querySelector('.h-carousel-wrapper');

        if (isWrap) {
            // 循环切换：淡出 → 跳转 → 淡入
            if (carousel._wrapping) return;
            carousel._wrapping = true;
            w.style.opacity = '0';
            setTimeout(function () {
                w.style.transition = 'none';
                w.style.transform = 'translateX(' + (-wrapped * 100) + '%)';
                void w.offsetHeight;
                w.style.transition = '';
                w.style.opacity = '1';
                carousel._wrapping = false;
            }, 150);
        } else {
            w.style.transform = 'translateX(' + (-wrapped * 100) + '%)';
        }

        var ind = carousel.querySelector('.h-indicator-current');
        if (ind) ind.textContent = wrapped + 1;
    }

    function resetAllHCarousels() {
        wrapper.querySelectorAll('.h-carousel').forEach(function (hc) {
            hGoTo(hc, 0);
        });
    }

    // ============================
    // PC 端键盘控制
    // ============================
    document.addEventListener('keydown', function (e) {
        if (modal && modal.classList.contains('active')) {
            if (e.key === 'Escape') window.closeModal();
            return;
        }

        // 检查是否有缩放状态
        var zoomedItem = photoFeed.querySelector('.h-carousel-item.zoomed');
        if (zoomedItem) {
            if (e.key === 'Escape' || e.key === '0') {
                e.preventDefault();
                resetZoom(zoomedItem);
            }
            return;
        }

        // 水平方向键：切换同标题内的图片
        if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
            var hc = getCurrentCarousel();
            if (hc) {
                e.preventDefault();
                var newIdx = e.key === 'ArrowRight' ? hc.currentIndex + 1 : hc.currentIndex - 1;
                hGoTo(hc.el, newIdx);
            }
            return;
        }

        // 垂直方向键：切换标题组
        var slides = getVisibleSlides();
        if (slides.length <= 1) return;

        if (e.key === 'ArrowDown' || e.key === 'j') {
            e.preventDefault();
            goToSlide(currentIndex + 1);
        } else if (e.key === 'ArrowUp' || e.key === 'k') {
            e.preventDefault();
            goToSlide(currentIndex - 1);
        }
    });

    // ============================
    // PC 端滚轮
    // ============================
    let lastWheelTime = 0;

    photoFeed.addEventListener('wheel', function (e) {
        var zoomedItem = photoFeed.querySelector('.h-carousel-item.zoomed');

        if (zoomedItem) {
            e.preventDefault();
            var delta = e.deltaY > 0 ? -0.2 : 0.2;
            var state = getZoomState(zoomedItem);
            setZoom(zoomedItem, Math.max(1, Math.min(5, state.scale + delta)));
            return;
        }

        if (window.innerWidth < 768) return;
        var now = Date.now();
        if (now - lastWheelTime < 600) return;
        lastWheelTime = now;

        // Shift + 滚轮 或 触控板水平滑动：切换同标题内图片
        if (e.shiftKey || Math.abs(e.deltaX) > Math.abs(e.deltaY)) {
            var hc = getCurrentCarousel();
            if (hc) {
                e.preventDefault();
                var dir = (e.deltaX || e.deltaY) > 0 ? 1 : -1;
                hGoTo(hc.el, hc.currentIndex + dir);
                return;
            }
        }

        // 普通滚轮：垂直翻页
        var slides = getVisibleSlides();
        if (slides.length <= 1) return;

        e.preventDefault();
        var direction = e.deltaY > 0 ? 1 : -1;
        goToSlide(currentIndex + direction);
    }, { passive: false });

    // ============================
    // 图片懒加载
    // ============================
    if ('IntersectionObserver' in window) {
        const imgObserver = new IntersectionObserver(function (entries) {
            entries.forEach(function (entry) {
                if (entry.isIntersecting) {
                    const img = entry.target;
                    if (img.dataset.src) { img.src = img.dataset.src; delete img.dataset.src; }
                    imgObserver.unobserve(img);
                }
            });
        }, { rootMargin: '200px' });
        document.querySelectorAll('img[data-src]').forEach(function (img) { imgObserver.observe(img); });
    }

    // ============================
    // 垂直 Transform 幻灯片系统
    // ============================
    var currentIndex = 0;
    var isJumping = false;
    var slideHeight = 0;
    var allSlides = [];

    var wrapper = document.createElement('div');
    wrapper.className = 'photo-slide-wrapper';
    wrapper.style.cssText = 'position:relative;width:100%;height:0;transition:transform 0.35s cubic-bezier(0.25,0.1,0.25,1);';
    var realSlides = Array.from(photoFeed.querySelectorAll('.photo-slide'));
    realSlides.forEach(function (s) { wrapper.appendChild(s); });
    photoFeed.appendChild(wrapper);

    function positionSlides() {
        slideHeight = photoFeed.clientHeight;
        allSlides.forEach(function (slide, i) {
            slide.style.top = (i * slideHeight) + 'px';
        });
    }

    function buildSlideArray() {
        wrapper.querySelectorAll('.loop-clone').forEach(function (el) { el.remove(); });
        var visible = Array.from(wrapper.querySelectorAll('.photo-slide'))
            .filter(function (s) { return s.style.display !== 'none' && !s.classList.contains('loop-clone'); });
        if (visible.length >= 2) {
            var firstClone = visible[0].cloneNode(true);
            var lastClone = visible[visible.length - 1].cloneNode(true);
            firstClone.classList.add('loop-clone');
            lastClone.classList.add('loop-clone');
            firstClone.querySelectorAll('[id]').forEach(function (el) { el.removeAttribute('id'); });
            lastClone.querySelectorAll('[id]').forEach(function (el) { el.removeAttribute('id'); });
            [firstClone, lastClone].forEach(function (clone) {
                clone.querySelectorAll('img[loading="lazy"]').forEach(function (img) {
                    img.removeAttribute('loading');
                    img.loading = 'eager';
                    if (img.src) { var s = img.src; img.src = ''; img.src = s; }
                });
            });
            wrapper.insertBefore(lastClone, visible[0]);
            wrapper.appendChild(firstClone);
        }
        allSlides = Array.from(wrapper.querySelectorAll('.photo-slide'))
            .filter(function(s) {
                return s.style.display !== 'none' || s.classList.contains('loop-clone');
            });
        positionSlides();
    }

    function goToSlide(index, animate) {
        if (isJumping) return;
        if (allSlides.length === 0) return;
        if (animate === undefined) animate = true;
        currentIndex = index;
        if (animate) {
            photoFeed.classList.remove('no-transition');
        } else {
            photoFeed.classList.add('no-transition');
        }
        wrapper.style.transform = 'translateY(' + (-currentIndex * slideHeight) + 'px)';
        if (!animate) {
            void wrapper.offsetHeight;
            photoFeed.classList.remove('no-transition');
        }
    }

    function checkLoop() {
        if (allSlides.length < 3) return;
        var lastIdx = allSlides.length - 1;
        if (currentIndex >= lastIdx) {
            isJumping = true;
            setTimeout(function () {
                isJumping = false;
                goToSlide(1, false);
            }, 50);
        } else if (currentIndex <= 0) {
            isJumping = true;
            setTimeout(function () {
                isJumping = false;
                goToSlide(lastIdx - 1, false);
            }, 50);
        }
    }

    // 初始化
    if (realSlides.length >= 2) {
        buildSlideArray();
        currentIndex = 1;
        goToSlide(1, false);

        setTimeout(function () { buildSlideArray(); positionSlides(); goToSlide(currentIndex, false); }, 150);
        setTimeout(function () { buildSlideArray(); positionSlides(); goToSlide(currentIndex, false); }, 500);
        if ('scrollRestoration' in history) history.scrollRestoration = 'manual';
        window.addEventListener('load', function () {
            buildSlideArray();
            positionSlides();
            goToSlide(currentIndex, false);
        });
        window.addEventListener('resize', function () {
            buildSlideArray();
            positionSlides();
            goToSlide(currentIndex, false);
        });
    } else if (realSlides.length === 1) {
        allSlides = realSlides;
        positionSlides();
    }

    wrapper.addEventListener('transitionend', function () {
        if (isJumping) return;
        checkLoop();
    });

    // ============================
    // 触摸手势（双轴：垂直翻页 + 水平翻图 + 缩放/平移）
    // ============================
    var directionLock = null; // 'vertical' | 'horizontal' | null
    var swipeStartX = 0, swipeStartY = 0, swipeStartTime = 0;
    var isSwiping = false;
    var touchState = { startDist: 0, startScale: 1, isPinching: false };
    var dragState = { dragging: false, startX: 0, startY: 0, lastX: 0, lastY: 0, item: null };
    var mobileLastTap = 0;

    photoFeed.addEventListener('touchstart', function (e) {
        if (e.touches.length === 2) {
            // 捏合缩放
            var pItem = e.target.closest('.h-carousel-item') || e.target.closest('.photo-slide');
            if (!pItem) return;
            var zoomItem = pItem.classList.contains('h-carousel-item') ? pItem : pItem.querySelector('.h-carousel-item');
            if (!zoomItem) return;
            e.preventDefault();
            touchState.isPinching = true;
            touchState.startDist = getTouchDist(e.touches);
            touchState.startScale = getZoomState(zoomItem).scale;
            touchState._zoomItem = zoomItem;
            directionLock = null;
            isSwiping = false;
            return;
        }

        if (e.touches.length !== 1) return;
        var slide = e.target.closest('.photo-slide');
        if (!slide) return;
        var item = e.target.closest('.h-carousel-item');

        // 双击检测
        var now = Date.now();
        if (now - mobileLastTap < 300 && item) {
            e.preventDefault();
            mobileLastTap = 0;
            var state = getZoomState(item);
            if (state.scale > 1) {
                resetZoom(item);
            } else {
                var rect = item.getBoundingClientRect();
                var t = e.touches[0];
                setZoom(item, 2.5, t.clientX - rect.left - rect.width / 2, t.clientY - rect.top - rect.height / 2);
            }
            directionLock = null;
            isSwiping = false;
            return;
        }
        mobileLastTap = now;

        // 缩放状态下拖拽平移
        if (item && getZoomState(item).scale > 1) {
            e.preventDefault();
            var zState = getZoomState(item);
            dragState.dragging = true;
            dragState.item = item;
            dragState.startX = e.touches[0].clientX;
            dragState.startY = e.touches[0].clientY;
            dragState.lastX = zState.x;
            dragState.lastY = zState.y;
            directionLock = null;
            isSwiping = false;
            return;
        }

        // 准备垂直/水平滑动
        directionLock = null;
        swipeStartX = e.touches[0].clientX;
        swipeStartY = e.touches[0].clientY;
        swipeStartTime = Date.now();
        isSwiping = true;
    }, { passive: false });

    photoFeed.addEventListener('touchmove', function (e) {
        // 捏合缩放
        if (e.touches.length === 2 && touchState.isPinching && touchState._zoomItem) {
            e.preventDefault();
            var dist = getTouchDist(e.touches);
            var newScale = touchState.startScale * (dist / touchState.startDist);
            setZoom(touchState._zoomItem, newScale);
            return;
        }

        // 缩放拖拽
        if (e.touches.length === 1 && dragState.dragging && dragState.item) {
            e.preventDefault();
            var state = getZoomState(dragState.item);
            var dx = (e.touches[0].clientX - dragState.startX) / state.scale;
            var dy = (e.touches[0].clientY - dragState.startY) / state.scale;
            state.x = dragState.lastX + dx;
            state.y = dragState.lastY + dy;
            clampPan(dragState.item);
            applyTransform(dragState.item);
            return;
        }

        // 垂直/水平滑动
        if (!isSwiping || e.touches.length !== 1 || isJumping) return;
        e.preventDefault();

        // 方向锁定
        if (directionLock) return;

        var deltaX = e.touches[0].clientX - swipeStartX;
        var deltaY = e.touches[0].clientY - swipeStartY;
        if (Math.abs(deltaX) < 10 && Math.abs(deltaY) < 10) return;

        if (Math.abs(deltaX) > Math.abs(deltaY)) {
            // 水平方向：检查当前幻灯片是否有水平轮播
            var hc = getCurrentCarousel();
            directionLock = hc ? 'horizontal' : 'vertical';
        } else {
            directionLock = 'vertical';
        }
    }, { passive: false });

    photoFeed.addEventListener('touchend', function (e) {
        if (e.touches.length < 2) touchState.isPinching = false;
        if (e.touches.length === 0) {
            dragState.dragging = false;
            dragState.item = null;
        }

        if (!isSwiping) return;
        isSwiping = false;
        if (e.changedTouches.length === 0) return;

        var deltaX = swipeStartX - e.changedTouches[0].clientX;
        var deltaY = swipeStartY - e.changedTouches[0].clientY;
        var deltaTime = Date.now() - swipeStartTime;
        var hThreshold = Math.max(30, photoFeed.clientWidth * 0.15);
        var vThreshold = Math.max(30, slideHeight * 0.15);

        if (directionLock === 'horizontal') {
            // 水平滑动：切换同标题内图片（支持循环）
            var hc = getCurrentCarousel();
            if (hc && !(hc.el._wrapping) && (Math.abs(deltaX) > hThreshold || (Math.abs(deltaX) > 10 && deltaTime < 300))) {
                if (deltaX > 0) {
                    hGoTo(hc.el, hc.currentIndex + 1);
                } else {
                    hGoTo(hc.el, hc.currentIndex - 1);
                }
            }
            mobileLastTap = 0;
        } else if (directionLock === 'vertical') {
            // 垂直滑动：切换标题组
            var visible = getVisibleSlides();
            if (visible.length > 1 && (Math.abs(deltaY) > vThreshold || (Math.abs(deltaY) > 10 && deltaTime < 300))) {
                if (deltaY > 0) {
                    goToSlide(currentIndex + 1);
                } else {
                    goToSlide(currentIndex - 1);
                }
                hideScrollHint();
            }
            mobileLastTap = 0;
        }
        directionLock = null;
    });

    // ============================
    // 双击缩放/还原 (PC)
    // ============================
    photoFeed.addEventListener('dblclick', function (e) {
        var item = e.target.closest('.h-carousel-item');
        if (!item) return;
        e.preventDefault();
        var state = getZoomState(item);
        if (state.scale > 1) {
            resetZoom(item);
        } else {
            var rect = item.getBoundingClientRect();
            setZoom(item, 2.5, e.clientX - rect.left - rect.width / 2, e.clientY - rect.top - rect.height / 2);
        }
    });

    // ============================
    // PC 端鼠标拖拽：缩放平移 + 水平轮播切换
    // ============================
    var mouseDrag = { active: false, startX: 0, startY: 0, lastX: 0, lastY: 0, item: null };
    var hDrag = { active: false, startX: 0, carousel: null };

    photoFeed.addEventListener('mousedown', function (e) {
        var item = e.target.closest('.h-carousel-item');
        if (e.target.closest('.action-btn')) return;

        // 缩放状态下：拖拽平移
        if (item && item.classList.contains('zoomed')) {
            e.preventDefault();
            var state = getZoomState(item);
            mouseDrag.active = true;
            mouseDrag.item = item;
            mouseDrag.startX = e.clientX;
            mouseDrag.startY = e.clientY;
            mouseDrag.lastX = state.x;
            mouseDrag.lastY = state.y;
            return;
        }

        // 非缩放状态：水平轮播拖拽
        var hc = getCurrentCarousel();
        if (hc) {
            e.preventDefault();
            hDrag.active = true;
            hDrag.startX = e.clientX;
            hDrag.carousel = hc.el;
        }
    });

    document.addEventListener('mousemove', function (e) {
        // 缩放拖拽
        if (mouseDrag.active && mouseDrag.item) {
            e.preventDefault();
            var state = getZoomState(mouseDrag.item);
            var dx = (e.clientX - mouseDrag.startX) / state.scale;
            var dy = (e.clientY - mouseDrag.startY) / state.scale;
            state.x = mouseDrag.lastX + dx;
            state.y = mouseDrag.lastY + dy;
            clampPan(mouseDrag.item);
            applyTransform(mouseDrag.item);
            return;
        }
        // 水平轮播拖拽：实时跟手
        if (hDrag.active && hDrag.carousel) {
            var diff = e.clientX - hDrag.startX;
            var idx = parseInt(hDrag.carousel.dataset.currentIndex || '0', 10);
            var offsetPct = (diff / hDrag.carousel.offsetWidth) * 100;
            var w = hDrag.carousel.querySelector('.h-carousel-wrapper');
            if (w) w.style.transform = 'translateX(' + (-idx * 100 + offsetPct) + '%)';
        }
    });

    document.addEventListener('mouseup', function (e) {
        // 缩放拖拽结束
        if (mouseDrag.active) {
            mouseDrag.active = false;
            mouseDrag.item = null;
            return;
        }
        // 水平轮播拖拽结束
        if (hDrag.active && hDrag.carousel) {
            var diff = e.clientX - hDrag.startX;
            var threshold = hDrag.carousel.offsetWidth * 0.15;
            var idx = parseInt(hDrag.carousel.dataset.currentIndex || '0', 10);
            if (Math.abs(diff) > threshold || (Math.abs(diff) > 10)) {
                var dir = diff > 0 ? -1 : 1;
                hGoTo(hDrag.carousel, idx + dir);
            } else {
                // 回弹到当前位置
                var w = hDrag.carousel.querySelector('.h-carousel-wrapper');
                if (w) w.style.transform = 'translateX(' + (-idx * 100) + '%)';
            }
            hDrag.active = false;
            hDrag.carousel = null;
        }
    });

    // ============================
    // 辅助函数
    // ============================
    function getTouchDist(touches) {
        var dx = touches[0].clientX - touches[1].clientX;
        var dy = touches[0].clientY - touches[1].clientY;
        return Math.sqrt(dx * dx + dy * dy);
    }
})();

// ============================
// 模态弹窗控制
// ============================
function openModal(type) {
    const modal = document.getElementById('modal');
    if (!modal) return;
    setTimeout(function () {
        modal.classList.add('active');
        document.body.style.overflow = 'hidden';
    }, 50);
}

function closeModal(event) {
    if (event && event.target) {
        const isBackdrop = event.target.classList.contains('modal-backdrop');
        const isCloseBtn = event.target.closest('.modal-close');
        const isCloseSuccess = event.target.closest('.btn-close-success');
        if (!isBackdrop && !isCloseBtn && !isCloseSuccess) return;
    }
    const modal = document.getElementById('modal');
    if (!modal) return;
    modal.classList.remove('active');
    document.body.style.overflow = '';
    setTimeout(function () {
        var content = document.getElementById('modal-content');
        if (content) content.innerHTML = '';
    }, 400);
}

// ============================
// HTMX 事件
// ============================
document.addEventListener('htmx:afterSwap', function (e) {
    if (e.detail.target.id === 'modal-content' && window.htmx) {
        htmx.process(e.detail.target);
        if (typeof I18N !== 'undefined') I18N.apply();
    }
});

document.addEventListener('htmx:responseError', function (e) {
    var content = document.getElementById('modal-content');
    if (content && e.detail.target.id === 'modal-content') {
        var title = typeof I18N !== 'undefined' ? I18N.t('error.request_failed') : '请求失败';
        var msg = typeof I18N !== 'undefined' ? I18N.t('error.retry') : '请稍后重试';
        var btn = typeof I18N !== 'undefined' ? I18N.t('consult.close') : '关闭';
        content.innerHTML = '<div class="success-panel"><h3>' + title + '</h3><p>' + msg + '</p><button class="btn-close-success" onclick="closeModal()">' + btn + '</button></div>';
    }
});
