let mediaRecorder;
let audioChunks = [];

document.addEventListener('DOMContentLoaded', () => {
    const voiceBtn = document.getElementById('voice-fill-btn');
    const badInput = document.getElementById('bad');
    const goodInput = document.getElementById('good');
    const tomorrowInput = document.getElementById('tomorrow');

    if (!voiceBtn) return;

    voiceBtn.addEventListener('click', async () => {
        if (mediaRecorder && mediaRecorder.state === 'recording') {
            mediaRecorder.stop();
            voiceBtn.classList.remove('recording');
            voiceBtn.textContent = 'Processing...';
            voiceBtn.disabled = true;
            return;
        }

        try {
            const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            mediaRecorder = new MediaRecorder(stream);
            audioChunks = [];

            mediaRecorder.ondataavailable = (event) => {
                audioChunks.push(event.data);
            };

            mediaRecorder.onstop = async () => {
                const audioBlob = new Blob(audioChunks, { type: 'audio/webm' });
                const formData = new FormData();
                formData.append('audio', audioBlob, 'voice.webm');

                try {
                    const response = await fetch('/magic-fill', {
                        method: 'POST',
                        body: formData
                    });

                    if (response.ok) {
                        const data = await response.json();
                        badInput.value = data.bad_thing || '';
                        goodInput.value = data.good_thing || '';
                        tomorrowInput.value = data.tomorrow || '';
                    } else {
                        alert('Magic Fill failed');
                    }
                } catch (err) {
                    console.error(err);
                    alert('Error processing voice');
                } finally {
                    voiceBtn.textContent = 'Voice Magic Fill';
                    voiceBtn.disabled = false;
                }
            };

            mediaRecorder.start();
            voiceBtn.classList.add('recording');
            voiceBtn.textContent = 'Stop Recording';
        } catch (err) {
            console.error(err);
            alert('Could not access microphone');
        }
    });
});
