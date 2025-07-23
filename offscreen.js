chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
    if (message.action === 'playChime') {
        const audio = new Audio('chime.mp3');
        audio.volume = 0.3;
        audio.play().catch(error => {
            console.error('Failed to play chime:', error);
        });
    }
});