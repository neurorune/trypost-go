import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\RssFeedController::index
* @see app/Http/Controllers/App/RssFeedController.php:25
* @route '/create/feeds'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/create/feeds',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::index
* @see app/Http/Controllers/App/RssFeedController.php:25
* @route '/create/feeds'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::index
* @see app/Http/Controllers/App/RssFeedController.php:25
* @route '/create/feeds'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::index
* @see app/Http/Controllers/App/RssFeedController.php:25
* @route '/create/feeds'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::index
* @see app/Http/Controllers/App/RssFeedController.php:25
* @route '/create/feeds'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::index
* @see app/Http/Controllers/App/RssFeedController.php:25
* @route '/create/feeds'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::index
* @see app/Http/Controllers/App/RssFeedController.php:25
* @route '/create/feeds'
*/
indexForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

/**
* @see \App\Http\Controllers\App\RssFeedController::collection
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
export const collection = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: collection.url(args, options),
    method: 'get',
})

collection.definition = {
    methods: ["get","head"],
    url: '/create/feeds/collections/{rssFeedCollection}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::collection
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
collection.url = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { rssFeedCollection: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { rssFeedCollection: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            rssFeedCollection: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        rssFeedCollection: typeof args.rssFeedCollection === 'object'
        ? args.rssFeedCollection.id
        : args.rssFeedCollection,
    }

    return collection.definition.url
            .replace('{rssFeedCollection}', parsedArgs.rssFeedCollection.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::collection
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
collection.get = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: collection.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::collection
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
collection.head = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: collection.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::collection
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
const collectionForm = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: collection.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::collection
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
collectionForm.get = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: collection.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::collection
* @see app/Http/Controllers/App/RssFeedController.php:37
* @route '/create/feeds/collections/{rssFeedCollection}'
*/
collectionForm.head = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: collection.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

collection.form = collectionForm

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:30
* @route '/create/feeds/{rssFeed}'
*/
export const show = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/create/feeds/{rssFeed}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:30
* @route '/create/feeds/{rssFeed}'
*/
show.url = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { rssFeed: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { rssFeed: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            rssFeed: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        rssFeed: typeof args.rssFeed === 'object'
        ? args.rssFeed.id
        : args.rssFeed,
    }

    return show.definition.url
            .replace('{rssFeed}', parsedArgs.rssFeed.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:30
* @route '/create/feeds/{rssFeed}'
*/
show.get = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:30
* @route '/create/feeds/{rssFeed}'
*/
show.head = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:30
* @route '/create/feeds/{rssFeed}'
*/
const showForm = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:30
* @route '/create/feeds/{rssFeed}'
*/
showForm.get = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::show
* @see app/Http/Controllers/App/RssFeedController.php:30
* @route '/create/feeds/{rssFeed}'
*/
showForm.head = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

/**
* @see \App\Http\Controllers\App\RssFeedController::store
* @see app/Http/Controllers/App/RssFeedController.php:44
* @route '/create/feeds'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/create/feeds',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::store
* @see app/Http/Controllers/App/RssFeedController.php:44
* @route '/create/feeds'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::store
* @see app/Http/Controllers/App/RssFeedController.php:44
* @route '/create/feeds'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::store
* @see app/Http/Controllers/App/RssFeedController.php:44
* @route '/create/feeds'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::store
* @see app/Http/Controllers/App/RssFeedController.php:44
* @route '/create/feeds'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\RssFeedController::refresh
* @see app/Http/Controllers/App/RssFeedController.php:55
* @route '/create/feeds/refresh'
*/
export const refresh = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: refresh.url(options),
    method: 'post',
})

refresh.definition = {
    methods: ["post"],
    url: '/create/feeds/refresh',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::refresh
* @see app/Http/Controllers/App/RssFeedController.php:55
* @route '/create/feeds/refresh'
*/
refresh.url = (options?: RouteQueryOptions) => {
    return refresh.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::refresh
* @see app/Http/Controllers/App/RssFeedController.php:55
* @route '/create/feeds/refresh'
*/
refresh.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: refresh.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::refresh
* @see app/Http/Controllers/App/RssFeedController.php:55
* @route '/create/feeds/refresh'
*/
const refreshForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: refresh.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::refresh
* @see app/Http/Controllers/App/RssFeedController.php:55
* @route '/create/feeds/refresh'
*/
refreshForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: refresh.url(options),
    method: 'post',
})

refresh.form = refreshForm

/**
* @see \App\Http\Controllers\App\RssFeedController::update
* @see app/Http/Controllers/App/RssFeedController.php:70
* @route '/create/feeds/{rssFeed}'
*/
export const update = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/create/feeds/{rssFeed}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::update
* @see app/Http/Controllers/App/RssFeedController.php:70
* @route '/create/feeds/{rssFeed}'
*/
update.url = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { rssFeed: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { rssFeed: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            rssFeed: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        rssFeed: typeof args.rssFeed === 'object'
        ? args.rssFeed.id
        : args.rssFeed,
    }

    return update.definition.url
            .replace('{rssFeed}', parsedArgs.rssFeed.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::update
* @see app/Http/Controllers/App/RssFeedController.php:70
* @route '/create/feeds/{rssFeed}'
*/
update.put = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::update
* @see app/Http/Controllers/App/RssFeedController.php:70
* @route '/create/feeds/{rssFeed}'
*/
const updateForm = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::update
* @see app/Http/Controllers/App/RssFeedController.php:70
* @route '/create/feeds/{rssFeed}'
*/
updateForm.put = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

update.form = updateForm

/**
* @see \App\Http\Controllers\App\RssFeedController::destroy
* @see app/Http/Controllers/App/RssFeedController.php:77
* @route '/create/feeds/{rssFeed}'
*/
export const destroy = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/create/feeds/{rssFeed}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\RssFeedController::destroy
* @see app/Http/Controllers/App/RssFeedController.php:77
* @route '/create/feeds/{rssFeed}'
*/
destroy.url = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { rssFeed: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { rssFeed: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            rssFeed: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        rssFeed: typeof args.rssFeed === 'object'
        ? args.rssFeed.id
        : args.rssFeed,
    }

    return destroy.definition.url
            .replace('{rssFeed}', parsedArgs.rssFeed.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedController::destroy
* @see app/Http/Controllers/App/RssFeedController.php:77
* @route '/create/feeds/{rssFeed}'
*/
destroy.delete = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::destroy
* @see app/Http/Controllers/App/RssFeedController.php:77
* @route '/create/feeds/{rssFeed}'
*/
const destroyForm = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedController::destroy
* @see app/Http/Controllers/App/RssFeedController.php:77
* @route '/create/feeds/{rssFeed}'
*/
destroyForm.delete = (args: { rssFeed: string | number | { id: string | number } } | [rssFeed: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const RssFeedController = { index, collection, show, store, refresh, update, destroy }

export default RssFeedController