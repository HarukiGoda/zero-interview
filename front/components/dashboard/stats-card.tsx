import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Application } from "@/gen/application/v1/application_pb"
import { Job } from "@/gen/job/v1/job_pb"
import { Briefcase, Users, Bot } from "lucide-react"

export interface StatsCardProps {
  jobs: Job[]
  applications: Application[]
}

export default function StatsCard({ jobs, applications }: StatsCardProps) {
  const activeJobsCount = jobs.filter((job) => job.status === "ACTIVE").length
  // const activeJobsAddedThisWeekCount = jobs.filter(
  //   (job) =>
  //     job.status === "ACTIVE" && job >= Date.now() - 7 * 24 * 60 * 60 * 1000
  // ).length
  const totalApplicationsCount = applications.length
  const totalApplicationsAddedTodayCount = applications.filter(
    (application) =>
      application.createdAt &&
      new Date(application.createdAt.nanos).toDateString() ===
        new Date().toDateString()
  ).length

  return (
    <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
      {/* 1. 掲載中の仕事 */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
          <CardTitle className="text-sm font-medium text-muted-foreground">
            アクティブな求人
          </CardTitle>
          <Briefcase className="h-4 w-4 text-muted-foreground" />
        </CardHeader>
        <CardContent>
          <div className="text-2xl font-bold">{activeJobsCount} 件</div>
          {/*<p className="mt-1 text-xs text-muted-foreground">
            <span className="font-medium text-emerald-600">+1件</span> 今週追加
          </p>*/}
        </CardContent>
      </Card>

      {/* 2. 応募者数 */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
          <CardTitle className="text-sm font-medium text-muted-foreground">
            総応募者数
          </CardTitle>
          <Users className="h-4 w-4 text-muted-foreground" />
        </CardHeader>
        <CardContent>
          <div className="text-2xl font-bold">{totalApplicationsCount} 人</div>
          <p className="mt-1 text-xs text-muted-foreground">
            <span className="font-medium text-emerald-600">
              +{totalApplicationsAddedTodayCount}人
            </span>{" "}
            本日
          </p>
        </CardContent>
      </Card>

      {/* 3. AI面接実行数 */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
          <CardTitle className="text-sm font-medium text-muted-foreground">
            AI面接 完了数
          </CardTitle>
          <Bot className="h-4 w-4 text-muted-foreground" />
        </CardHeader>
        <CardContent>
          <div className="text-2xl font-bold">--- 件</div>
          <p className="mt-1 text-xs text-muted-foreground">
            平均スコア:{" "}
            <span className="font-medium text-foreground">--- / 100</span>
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
