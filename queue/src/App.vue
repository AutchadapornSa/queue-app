<template>
  <div id="app">
    <div class="queue-container">
      <!-- IT 05-1 -->
      <div v-if="currentView === 'main'" class="card">
        <button class="btn btn-primary btn-get-ticket" @click="getTicket">
          รับบัตรคิว
        </button>
        <button class="btn btn-secondary btn-clear-queue" @click="resetQueue">
          ล้างคิว
        </button>
      </div>

      <!-- IT 05-2 -->
      <div v-if="currentView === 'ticket'" class="card ticket-screen">
        <div class="ticket-header">หมายเลขคิว</div>
        <div class="ticket-number">{{ ticketNumber }}</div>
        <div class="ticket-timestamp">{{ ticketTime }}</div>
        <button class="btn btn-primary btn-back" @click="goHome">
          กลับไปหน้ารับบัตรคิว
        </button>
      </div>

      <!-- IT 05-3 -->
      <div v-if="currentView === 'reset'" class="card reset-screen">
        <button class="btn btn-primary btn-clear-confirm" @click="confirmReset">
          ล้างคิว
        </button>
        <div class="ticket-header">หมายเลขคิวปัจจุบัน</div>
        <div class="ticket-number">{{ lastTicketNumber }}</div>
        <button class="btn btn-primary btn-back" @click="goHome">
          กลับไปหน้ารับบัตรคิว
        </button>
      </div>

    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';


const currentView = ref('main'); 
const ticketNumber = ref('');
const lastTicketNumber = ref('A5'); 
const ticketTime = ref('');

const API_BASE_URL = 'http://localhost:8080/api';


const formatDateTime = (date) => {
  const day = String(date.getDate()).padStart(2, '0');
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const year = date.getFullYear();
  const hours = String(date.getHours()).padStart(2, '0');
  const minutes = String(date.getMinutes()).padStart(2, '0');
  return `วันที่ : ${day}/${month}/${year} เวลา : ${hours}:${minutes} น.`;
};

const getTicket = async () => {
  try {
    const response = await fetch(`${API_BASE_URL}/next-queue`, {
      method: 'POST',
    });
    if (!response.ok) throw new Error('Failed to get ticket');
    
    const data = await response.json();
    ticketNumber.value = data.ticketNumber;
    lastTicketNumber.value = data.ticketNumber;
    ticketTime.value = formatDateTime(new Date());
    currentView.value = 'ticket';
  } catch (error) {
    console.error('Error getting ticket:', error);
    alert('ไม่สามารถเชื่อมต่อกับเซิร์ฟเวอร์ได้');
  }
};


const resetQueue = () => {
  currentView.value = 'reset';
};

const confirmReset = async () => {
  try {
    const response = await fetch(`${API_BASE_URL}/reset-queue`, {
      method: 'POST',
    });
    if (!response.ok) throw new Error('Failed to reset queue');
    
    alert('ล้างคิวสำเร็จแล้ว คิวต่อไปคือ A0');
    goHome();
  } catch (error) {
    console.error('Error resetting queue:', error);
    alert('ไม่สามารถเชื่อมต่อกับเซิร์ฟเวอร์ได้');
  }
};

const goHome = () => {
  currentView.value = 'main';
};
</script>

<style>
@import url('https://fonts.googleapis.com/css2?family=Kanit:wght@400;700&display=swap');

:root {
  --primary-blue: #3b82f6;
  --secondary-gray: #a0aec0;
  --text-dark: #2d3748;
  --text-light: #718096;
  --background-color: #e2e8f0;
  --card-background: #ffffff;
  --border-color: #cbd5e0;
}

body {
  font-family: 'Kanit', sans-serif;
  background-color: var(--background-color);
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  margin: 0;
}

#app {
  display: flex;
  justify-content: center;
  align-items: center;
}

.queue-container {
  width: 500px;
  height: 400px;
}

.card {
  width: 100%;
  height: 100%;
  background-color: var(--card-background);
  border: 1px solid var(--border-color);
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  padding: 2rem;
}

.btn {
  border: none;
  border-radius: 8px;
  font-family: 'Kanit', sans-serif;
  font-size: 1.1rem;
  cursor: pointer;
  transition: transform 0.1s ease-in-out;
  color: white;
}

.btn:active {
  transform: scale(0.98);
}

.btn-primary {
  background-color: lightblue;
}

.btn-secondary {
  background-color: gray;
}

.btn-get-ticket {
  font-size: 2.5rem;
  font-weight: 700;
  padding: 1.5rem 3rem;
  border-radius: 16px;
  margin-bottom: 2rem;
}

.btn-clear-queue {
  padding: 0.75rem 2rem;
}

.ticket-screen {
  justify-content: space-between;
}

.ticket-header {
  font-size: 1.5rem;
  color: var(--text-dark);
  margin-top: 1rem;
}

.ticket-number {
  font-size: 9rem;
  font-weight: 700;
  color: black;
  line-height: 1; 
  flex-grow: 1; 
  display: flex;
  align-items: center;
  justify-content: center;
}

.ticket-timestamp {
  font-size: 1rem;
  color: grey;
}

.btn-back {
  padding: 0.75rem 1.5rem;
  margin-bottom: 1rem;
  width: 60%;
}


.reset-screen {
  justify-content: space-between;
}

.btn-clear-confirm {
  padding: 0.75rem 1.5rem;
  margin-top: 1rem;
  width: 60%;
}
</style>