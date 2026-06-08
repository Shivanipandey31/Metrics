"use client";
import { useEffect, useState } from "react";
// Define the Metrics interface to type the data we expect from the API
interface Metrics {
  cpu: number;
  memory: number;
  timestamp: string;
}

export default function Home() {
  const [metrics, setMetrics] = useState<Metrics | null>(null);
  const [history, setHistory] = useState<Metrics[]>([]);

  async function fetchMetrics() {
    try {
      const metricsRes = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/metrics`);
      const metricsData = await metricsRes.json();

      const historyRes = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/history`);
      const historyData = await historyRes.json();

      setMetrics(metricsData);
      setHistory(historyData);
    } catch (error) {
      console.error("Error fetching metrics:", error);
    }
  }

  useEffect(() => {
    fetchMetrics();

    const interval = setInterval(fetchMetrics, 5000);

    return () => clearInterval(interval);
  }, []);

  return (
    <main className="min-h-screen bg-gray-900 text-white p-8">
      <h1 className="text-4xl font-bold mb-8 text-blue-400">
        Metrics Dashboard
      </h1>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-10">
        <div className="bg-gray-800 p-6 rounded-xl">
          <h2 className="text-xl mb-2">CPU Usage</h2>

          <p className="text-3xl font-bold text-green-400">
            {metrics ? `${metrics.cpu.toFixed(2)}%` : "Loading..."}
          </p>
        </div>

        <div className="bg-gray-800 p-6 rounded-xl">
          <h2 className="text-xl mb-2">Memory Usage</h2>

          <p className="text-3xl font-bold text-yellow-400">
            {metrics ? `${metrics.memory.toFixed(2)}%` : "Loading..."}
          </p>
        </div>
      </div>

      <div className="mb-10">
        <p className="text-gray-400">
          Last Updated: {metrics?.timestamp || "Loading..."}
        </p>
      </div>

      <div className="bg-gray-800 p-6 rounded-xl overflow-x-auto">
        <h2 className="text-2xl font-bold mb-4">
          Metrics History
        </h2>

        <table className="w-full text-left">
          <thead>
            <tr className="border-b border-gray-700">
              <th className="py-2">CPU %</th>
              <th className="py-2">Memory %</th>
              <th className="py-2">Timestamp</th>
            </tr>
          </thead>

          <tbody>
            {history.map((item, index) => (
              <tr
                key={index}
                className="border-b border-gray-700"
              >
                <td className="py-2">
                  {item.cpu.toFixed(2)}
                </td>

                <td className="py-2">
                  {item.memory.toFixed(2)}
                </td>

                <td className="py-2">
                  {item.timestamp}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </main>
  );
}