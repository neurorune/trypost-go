import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/welcome/software',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WelcomeController::store
* @see app/Http/Controllers/App/WelcomeController.php:124
* @route '/welcome/software'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

const software = {
    store: Object.assign(store, store),
}

export default software