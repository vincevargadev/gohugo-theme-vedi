function setupBackToTop() {
  const intersectionObserver = new IntersectionObserver(function(entries) {
    const topBtn = document.querySelector('.top-of-site-link');
    if (topBtn === null) return;

    topBtn.dataset.visible = entries[0].boundingClientRect.y < 0;
  });

  const topAnchor = document.querySelector('#top-of-site-anchor');
  if (topAnchor !== null) {
    intersectionObserver.observe(topAnchor);
  }
}

function setupSidebarToggle() {
  const sidebarToggle = document.querySelector('.sidebar-toggle');
  const sidebarCheckbox = document.getElementById('sidebar-toggle');
  const sidebar = document.querySelector('.sidebar');

  if (!sidebarToggle || !sidebarCheckbox) return;

  // Make the label keyboard accessible
  sidebarToggle.setAttribute('tabindex', '0');
  sidebarToggle.setAttribute('role', 'button');
  
  sidebarToggle.addEventListener('keydown', function(event) {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      sidebarCheckbox.checked = !sidebarCheckbox.checked;
    }
  });

  // Close sidebar when clicking outside
  // Use mousedown instead of click to avoid race conditions with the toggle
  document.addEventListener('mousedown', function(event) {
    if (!sidebarCheckbox.checked) return; // Sidebar is closed, nothing to do
    
    const clickedOnSidebar = sidebar && sidebar.contains(event.target);
    const clickedOnToggle = sidebarToggle.contains(event.target);
    
    if (!clickedOnSidebar && !clickedOnToggle) {
      sidebarCheckbox.checked = false;
    }
  });

  // Close sidebar with Escape key
  document.addEventListener('keydown', function(event) {
    if (event.key === 'Escape' && sidebarCheckbox.checked) {
      sidebarCheckbox.checked = false;
      sidebarToggle.focus(); // Return focus to toggle
    }
  });

  // Swipe gesture support
  setupSidebarSwipe(sidebar, sidebarCheckbox);
}

function setupSidebarSwipe(sidebar, sidebarCheckbox) {
  if (!sidebar || !sidebarCheckbox) return;

  const EDGE_THRESHOLD = 30; // px from left edge to start swipe-to-open
  const VELOCITY_THRESHOLD = 0.3; // px/ms for fast swipes

  let touchStartX = 0;
  let touchStartY = 0;
  let touchStartTime = 0;
  let lastTouchX = 0;
  let lastTouchTime = 0;
  let isDragging = false;
  let swipeTarget = null; // 'open' or 'close'
  let sidebarWidth = 0;

  function getSidebarWidth() {
    return sidebar.offsetWidth;
  }

  function disableTransition() {
    sidebar.style.transition = 'none';
  }

  function setTransitionDuration(duration) {
    sidebar.style.transition = `transform ${duration}ms cubic-bezier(0.2, 0, 0, 1), visibility ${duration}ms`;
  }

  function setSidebarPosition(x) {
    // x is 0 (fully open) to -sidebarWidth (fully closed)
    sidebar.style.transform = `translateX(${x}px)`;
    sidebar.style.visibility = 'visible';
  }

  function resetSidebarStyle() {
    sidebar.style.transform = '';
    sidebar.style.visibility = '';
    sidebar.style.transition = '';
  }

  document.addEventListener('touchstart', function(e) {
    const touch = e.touches[0];
    touchStartX = touch.clientX;
    touchStartY = touch.clientY;
    touchStartTime = Date.now();
    lastTouchX = touchStartX;
    lastTouchTime = touchStartTime;
    isDragging = false;
    swipeTarget = null;
    sidebarWidth = getSidebarWidth();

    // Determine swipe intent
    if (!sidebarCheckbox.checked && touchStartX < EDGE_THRESHOLD) {
      swipeTarget = 'open';
    } else if (sidebarCheckbox.checked && sidebar.contains(e.target)) {
      swipeTarget = 'close';
    }
  }, { passive: true });

  document.addEventListener('touchmove', function(e) {
    if (!swipeTarget) return;

    const touch = e.touches[0];
    const deltaX = touch.clientX - touchStartX;
    const deltaY = touch.clientY - touchStartY;

    // Start dragging if horizontal movement dominates
    if (!isDragging && Math.abs(deltaX) > 10 && Math.abs(deltaX) > Math.abs(deltaY)) {
      isDragging = true;
      disableTransition();
    }

    if (!isDragging) return;

    // Prevent vertical scrolling while dragging sidebar
    e.preventDefault();

    // Track for velocity calculation
    lastTouchX = touch.clientX;
    lastTouchTime = Date.now();

    // Calculate sidebar position
    let position;
    if (swipeTarget === 'open') {
      // Opening: start from -sidebarWidth, move towards 0
      position = Math.min(0, Math.max(-sidebarWidth, -sidebarWidth + deltaX));
    } else {
      // Closing: start from 0, move towards -sidebarWidth
      position = Math.min(0, Math.max(-sidebarWidth, deltaX));
    }

    setSidebarPosition(position);
  }, { passive: false });

  document.addEventListener('touchend', function(e) {
    if (!isDragging || !swipeTarget) {
      swipeTarget = null;
      return;
    }

    const touch = e.changedTouches[0];
    const deltaX = touch.clientX - touchStartX;
    const deltaTime = Date.now() - lastTouchTime;
    const recentDeltaX = touch.clientX - lastTouchX;
    const velocity = deltaTime > 0 ? recentDeltaX / deltaTime : 0; // px/ms

    // Calculate current position
    let currentPosition;
    if (swipeTarget === 'open') {
      currentPosition = -sidebarWidth + deltaX;
    } else {
      currentPosition = deltaX;
    }
    // Clamp to valid range
    currentPosition = Math.min(0, Math.max(-sidebarWidth, currentPosition));
    const openPercent = (sidebarWidth + currentPosition) / sidebarWidth;

    // Decide whether to open or close based on position and velocity
    const shouldOpen = velocity > VELOCITY_THRESHOLD || 
                       (velocity > -VELOCITY_THRESHOLD && openPercent > 0.5);

    // Calculate remaining distance to target
    const targetPosition = shouldOpen ? 0 : -sidebarWidth;
    const remainingDistance = Math.abs(targetPosition - currentPosition);

    // Calculate duration based on velocity, maintaining momentum feel
    // Use velocity to determine duration, with min/max bounds
    const absVelocity = Math.abs(velocity);
    let duration;
    if (absVelocity > 0.1) {
      // Fast swipe: duration based on velocity (faster swipe = shorter duration)
      duration = Math.min(300, Math.max(80, remainingDistance / absVelocity));
    } else {
      // Slow/no velocity: duration based on distance
      duration = Math.min(200, Math.max(80, remainingDistance * 0.8));
    }

    // Set dynamic transition and trigger animation
    setTransitionDuration(duration);

    if (shouldOpen) {
      sidebarCheckbox.checked = true;
    } else {
      sidebarCheckbox.checked = false;
    }

    // Reset inline styles after transition completes
    setTimeout(resetSidebarStyle, duration + 50);

    // Reset state
    isDragging = false;
    swipeTarget = null;
  }, { passive: true });

  // Also handle touchcancel
  document.addEventListener('touchcancel', function() {
    if (isDragging) {
      resetSidebarStyle();
    }
    isDragging = false;
    swipeTarget = null;
  }, { passive: true });
}

document.addEventListener('DOMContentLoaded', () => {
  setupBackToTop();
  setupSidebarToggle();
});
