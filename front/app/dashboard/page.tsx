"use client"

import ApplicationsList from "@/components/dashboard/application-list"
import StatsCard from "@/components/dashboard/stats-card"
import { ThemeProvider } from "@/components/theme-provider"
import { Skeleton } from "@/components/ui/skeleton"
import { ApplicationService } from "@/gen/application/v1/application_pb"
import { JobService } from "@/gen/job/v1/job_pb"
import { useSuspenseQuery } from "@connectrpc/connect-query"
import { Suspense } from "react"

export default function Page() {
  return (
    <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
      <Suspense fallback={<Skeleton className="h-64 w-full rounded-md" />}>
        <Internal />
      </Suspense>
    </ThemeProvider>
  )
}

function Internal() {
  const { data: jobs, error: jobError } = useSuspenseQuery(
    JobService.method.listJobs,
    {}
  )

  console.log("jobs", jobs)

  const { data: applications, error: applicationsError } = useSuspenseQuery(
    ApplicationService.method.listAllApplications,
    {
      jobIds: jobs.jobs.map((job) => job.jobId),
    }
  )

  return (
    <main className="flex flex-col gap-4 p-4">
      <h1 className="text-2xl font-bold tracking-tight">Dashboard</h1>
      <span className="text-muted-foreground">Welcome back, User!</span>
      <StatsCard jobs={jobs.jobs} applications={applications.applications} />

      <ApplicationsList data={applications.applications} />
    </main>
  )
}
