import ApplicationsList from "@/components/dashboard/application-list"
import StatsCard from "@/components/dashboard/stats-card"
import { ThemeProvider } from "@/components/theme-provider"

export default function Page() {
  return (
    <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
      <main className="flex flex-col gap-4 p-4">
        <h1 className="text-2xl font-bold tracking-tight">Dashboard</h1>
        <span className="text-muted-foreground">Welcome back, User!</span>
        <StatsCard jobs={[]} applications={[]} />

        <ApplicationsList data={[]} />
      </main>
    </ThemeProvider>
  )
}
