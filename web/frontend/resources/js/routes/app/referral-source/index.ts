import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ReferralSourceController::store
* @see app/Http/Controllers/App/ReferralSourceController.php:17
* @route '/referral-source'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/referral-source',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\ReferralSourceController::store
* @see app/Http/Controllers/App/ReferralSourceController.php:17
* @route '/referral-source'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ReferralSourceController::store
* @see app/Http/Controllers/App/ReferralSourceController.php:17
* @route '/referral-source'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ReferralSourceController::store
* @see app/Http/Controllers/App/ReferralSourceController.php:17
* @route '/referral-source'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ReferralSourceController::store
* @see app/Http/Controllers/App/ReferralSourceController.php:17
* @route '/referral-source'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

const referralSource = {
    store: Object.assign(store, store),
}

export default referralSource