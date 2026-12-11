import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/welcome/goals',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:83
* @route '/welcome/goals'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

const goals = {
    store: Object.assign(store, store),
}

export default goals