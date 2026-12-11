import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::store
* @see app/Http/Controllers/App/RssFeedCollectionController.php:18
* @route '/create/feed-collections'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/create/feed-collections',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::store
* @see app/Http/Controllers/App/RssFeedCollectionController.php:18
* @route '/create/feed-collections'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::store
* @see app/Http/Controllers/App/RssFeedCollectionController.php:18
* @route '/create/feed-collections'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::store
* @see app/Http/Controllers/App/RssFeedCollectionController.php:18
* @route '/create/feed-collections'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::store
* @see app/Http/Controllers/App/RssFeedCollectionController.php:18
* @route '/create/feed-collections'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::update
* @see app/Http/Controllers/App/RssFeedCollectionController.php:25
* @route '/create/feed-collections/{rssFeedCollection}'
*/
export const update = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/create/feed-collections/{rssFeedCollection}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::update
* @see app/Http/Controllers/App/RssFeedCollectionController.php:25
* @route '/create/feed-collections/{rssFeedCollection}'
*/
update.url = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return update.definition.url
            .replace('{rssFeedCollection}', parsedArgs.rssFeedCollection.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::update
* @see app/Http/Controllers/App/RssFeedCollectionController.php:25
* @route '/create/feed-collections/{rssFeedCollection}'
*/
update.put = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::update
* @see app/Http/Controllers/App/RssFeedCollectionController.php:25
* @route '/create/feed-collections/{rssFeedCollection}'
*/
const updateForm = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::update
* @see app/Http/Controllers/App/RssFeedCollectionController.php:25
* @route '/create/feed-collections/{rssFeedCollection}'
*/
updateForm.put = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\App\RssFeedCollectionController::destroy
* @see app/Http/Controllers/App/RssFeedCollectionController.php:32
* @route '/create/feed-collections/{rssFeedCollection}'
*/
export const destroy = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/create/feed-collections/{rssFeedCollection}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::destroy
* @see app/Http/Controllers/App/RssFeedCollectionController.php:32
* @route '/create/feed-collections/{rssFeedCollection}'
*/
destroy.url = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return destroy.definition.url
            .replace('{rssFeedCollection}', parsedArgs.rssFeedCollection.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::destroy
* @see app/Http/Controllers/App/RssFeedCollectionController.php:32
* @route '/create/feed-collections/{rssFeedCollection}'
*/
destroy.delete = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::destroy
* @see app/Http/Controllers/App/RssFeedCollectionController.php:32
* @route '/create/feed-collections/{rssFeedCollection}'
*/
const destroyForm = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\RssFeedCollectionController::destroy
* @see app/Http/Controllers/App/RssFeedCollectionController.php:32
* @route '/create/feed-collections/{rssFeedCollection}'
*/
destroyForm.delete = (args: { rssFeedCollection: string | number | { id: string | number } } | [rssFeedCollection: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const feedCollections = {
    store: Object.assign(store, store),
    update: Object.assign(update, update),
    destroy: Object.assign(destroy, destroy),
}

export default feedCollections