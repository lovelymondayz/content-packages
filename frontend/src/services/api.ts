import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
})

export interface Client {
  id: number
  name: string
  email: string
  status: string
  created_at: string
}

export interface CalendarEvent {
  id: number
  title: string
  date: string
  status: string
}

export async function getClients(): Promise<Client[]> {
  const { data } = await api.get('/clients')
  return data
}

export async function createClient(client: { name: string; email: string }): Promise<Client> {
  const { data } = await api.post('/clients', client)
  return data
}

export async function generateContent(clientId: number, params: { topic: string; tone: string; format: string }) {
  const { data } = await api.post(`/clients/${clientId}/generate`, params)
  return data
}

export async function getCalendar(clientId: number): Promise<CalendarEvent[]> {
  const { data } = await api.get(`/clients/${clientId}/calendar`)
  return data
}

export default api