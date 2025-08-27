import { mount } from '@vue/test-utils';
import { describe, it, expect, beforeEach, vi } from 'vitest';
import App from './App.vue';
import { nextTick } from 'vue';

global.fetch = vi.fn();

function createFetchResponse(data) {
  return { json: () => new Promise(resolve => resolve(data)), ok: true };
}

describe('Queue App', () => {
  beforeEach(() => {
    fetch.mockClear();
  });

  it('renders the main screen (IT 05-1) initially', () => {
    const wrapper = mount(App);
    expect(wrapper.find('.btn-get-ticket').exists()).toBe(true);
    expect(wrapper.text()).toContain('รับบัตรคิว');
  });

  it('gets a ticket and displays the ticket screen (IT 05-2) on button click', async () => {
    const mockTicket = { ticketNumber: 'B5' };
    fetch.mockResolvedValue(createFetchResponse(mockTicket));

    const wrapper = mount(App);
    await wrapper.find('.btn-get-ticket').trigger('click');

    await nextTick();

    expect(fetch).toHaveBeenCalledWith('http://localhost:8080/api/next-queue', { method: 'POST' });

    expect(wrapper.find('.ticket-screen').exists()).toBe(true);
    expect(wrapper.text()).toContain('หมายเลขคิว');
    expect(wrapper.text()).toContain('B5');
  });

  it('navigates to the reset confirmation screen (IT 05-3) when "ล้างคิว" is clicked', async () => {
    const wrapper = mount(App);
    await wrapper.find('.btn-clear-queue').trigger('click');
    await nextTick();

    expect(wrapper.find('.reset-screen').exists()).toBe(true);
    expect(wrapper.text()).toContain('หมายเลขคิวปัจจุบัน');

    expect(wrapper.find('.btn-clear-confirm').exists()).toBe(true);
  });

  it('resets the queue and returns to the main screen after confirmation', async () => {
    fetch.mockResolvedValue(createFetchResponse({ message: 'Queue reset' }));
    window.alert = vi.fn();

    const wrapper = mount(App);
    
    await wrapper.find('.btn-clear-queue').trigger('click');
    await nextTick();
    
    await wrapper.find('.btn-clear-confirm').trigger('click');
    await nextTick();

    expect(fetch).toHaveBeenCalledWith('http://localhost:8080/api/reset-queue', { method: 'POST' });
    
    expect(window.alert).toHaveBeenCalledWith('ล้างคิวสำเร็จแล้ว คิวต่อไปคือ A0');

    expect(wrapper.find('.main-screen').exists()).toBe(false); 
    expect(wrapper.find('.btn-get-ticket').exists()).toBe(true);
  });
});