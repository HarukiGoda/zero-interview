import { JobService } from "@/gen/job/v1/job_pb"
import { useMutation, useSuspenseQuery } from "@connectrpc/connect-query"

export default function Page() {
  const {
    mutate,
    isPending,
    error: createJobError,
  } = useMutation(JobService.method.createJob)
  const { data, error: listJobError } = useSuspenseQuery(
    JobService.method.listJobs
  )
}
