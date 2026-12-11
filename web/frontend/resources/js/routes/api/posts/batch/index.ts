import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:102
* @route '/api/posts/batch'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/api/posts/batch',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:102
* @route '/api/posts/batch'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:102
* @route '/api/posts/batch'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:102
* @route '/api/posts/batch'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\PostController::store
* @see app/Http/Controllers/Api/PostController.php:102
* @route '/api/posts/batch'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

const batch = {
    store: Object.assign(store, store),
}

export default batch