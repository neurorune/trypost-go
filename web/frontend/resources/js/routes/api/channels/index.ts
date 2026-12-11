import insights from './insights'
import postingSchedule from './posting-schedule'
import queue from './queue'

const channels = {
    insights: Object.assign(insights, insights),
    postingSchedule: Object.assign(postingSchedule, postingSchedule),
    queue: Object.assign(queue, queue),
}

export default channels