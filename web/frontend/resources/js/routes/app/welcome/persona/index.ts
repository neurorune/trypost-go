import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/welcome/persona',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:45
* @route '/welcome/persona'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

const persona = {
    store: Object.assign(store, store),
}

export default persona