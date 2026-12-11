import ideaStages from './idea-stages'
import ideas from './ideas'
import feeds from './feeds'
import feedCollections from './feed-collections'
import feedItems from './feed-items'
import templates from './templates'

const create = {
    ideaStages: Object.assign(ideaStages, ideaStages),
    ideas: Object.assign(ideas, ideas),
    feeds: Object.assign(feeds, feeds),
    feedCollections: Object.assign(feedCollections, feedCollections),
    feedItems: Object.assign(feedItems, feedItems),
    templates: Object.assign(templates, templates),
}

export default create