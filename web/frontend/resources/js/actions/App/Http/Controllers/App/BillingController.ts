import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
export const subscribe = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: subscribe.url(options),
    method: 'get',
})

subscribe.definition = {
    methods: ["get","head"],
    url: '/subscribe',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribe.url = (options?: RouteQueryOptions) => {
    return subscribe.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribe.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: subscribe.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribe.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: subscribe.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
const subscribeForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscribe.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribeForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscribe.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::subscribe
* @see app/Http/Controllers/App/BillingController.php:25
* @route '/subscribe'
*/
subscribeForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: subscribe.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

subscribe.form = subscribeForm

/**
* @see \App\Http\Controllers\App\BillingController::processing
* @see app/Http/Controllers/App/BillingController.php:30
* @route '/billing/processing'
*/
export const processing = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: processing.url(options),
    method: 'get',
})

processing.definition = {
    methods: ["get","head"],
    url: '/billing/processing',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\BillingController::processing
* @see app/Http/Controllers/App/BillingController.php:30
* @route '/billing/processing'
*/
processing.url = (options?: RouteQueryOptions) => {
    return processing.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\BillingController::processing
* @see app/Http/Controllers/App/BillingController.php:30
* @route '/billing/processing'
*/
processing.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: processing.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::processing
* @see app/Http/Controllers/App/BillingController.php:30
* @route '/billing/processing'
*/
processing.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: processing.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\BillingController::processing
* @see app/Http/Controllers/App/BillingController.php:30
* @route '/billing/processing'
*/
const processingForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: processing.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::processing
* @see app/Http/Controllers/App/BillingController.php:30
* @route '/billing/processing'
*/
processingForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: processing.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::processing
* @see app/Http/Controllers/App/BillingController.php:30
* @route '/billing/processing'
*/
processingForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: processing.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

processing.form = processingForm

/**
* @see \App\Http\Controllers\App\BillingController::index
* @see app/Http/Controllers/App/BillingController.php:45
* @route '/settings/account/billing'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/settings/account/billing',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\BillingController::index
* @see app/Http/Controllers/App/BillingController.php:45
* @route '/settings/account/billing'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\BillingController::index
* @see app/Http/Controllers/App/BillingController.php:45
* @route '/settings/account/billing'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::index
* @see app/Http/Controllers/App/BillingController.php:45
* @route '/settings/account/billing'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\BillingController::index
* @see app/Http/Controllers/App/BillingController.php:45
* @route '/settings/account/billing'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::index
* @see app/Http/Controllers/App/BillingController.php:45
* @route '/settings/account/billing'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::index
* @see app/Http/Controllers/App/BillingController.php:45
* @route '/settings/account/billing'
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
* @see \App\Http\Controllers\App\BillingController::portal
* @see app/Http/Controllers/App/BillingController.php:106
* @route '/settings/account/billing/portal'
*/
export const portal = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: portal.url(options),
    method: 'get',
})

portal.definition = {
    methods: ["get","head"],
    url: '/settings/account/billing/portal',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\BillingController::portal
* @see app/Http/Controllers/App/BillingController.php:106
* @route '/settings/account/billing/portal'
*/
portal.url = (options?: RouteQueryOptions) => {
    return portal.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\BillingController::portal
* @see app/Http/Controllers/App/BillingController.php:106
* @route '/settings/account/billing/portal'
*/
portal.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: portal.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::portal
* @see app/Http/Controllers/App/BillingController.php:106
* @route '/settings/account/billing/portal'
*/
portal.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: portal.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\BillingController::portal
* @see app/Http/Controllers/App/BillingController.php:106
* @route '/settings/account/billing/portal'
*/
const portalForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: portal.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::portal
* @see app/Http/Controllers/App/BillingController.php:106
* @route '/settings/account/billing/portal'
*/
portalForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: portal.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\BillingController::portal
* @see app/Http/Controllers/App/BillingController.php:106
* @route '/settings/account/billing/portal'
*/
portalForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: portal.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

portal.form = portalForm

/**
* @see \App\Http\Controllers\App\BillingController::changePlan
* @see app/Http/Controllers/App/BillingController.php:72
* @route '/settings/account/billing/change-plan'
*/
export const changePlan = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: changePlan.url(options),
    method: 'post',
})

changePlan.definition = {
    methods: ["post"],
    url: '/settings/account/billing/change-plan',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\BillingController::changePlan
* @see app/Http/Controllers/App/BillingController.php:72
* @route '/settings/account/billing/change-plan'
*/
changePlan.url = (options?: RouteQueryOptions) => {
    return changePlan.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\BillingController::changePlan
* @see app/Http/Controllers/App/BillingController.php:72
* @route '/settings/account/billing/change-plan'
*/
changePlan.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: changePlan.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\BillingController::changePlan
* @see app/Http/Controllers/App/BillingController.php:72
* @route '/settings/account/billing/change-plan'
*/
const changePlanForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: changePlan.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\BillingController::changePlan
* @see app/Http/Controllers/App/BillingController.php:72
* @route '/settings/account/billing/change-plan'
*/
changePlanForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: changePlan.url(options),
    method: 'post',
})

changePlan.form = changePlanForm

/**
* @see \App\Http\Controllers\App\BillingController::checkout
* @see app/Http/Controllers/App/BillingController.php:89
* @route '/settings/account/billing/checkout'
*/
export const checkout = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: checkout.url(options),
    method: 'post',
})

checkout.definition = {
    methods: ["post"],
    url: '/settings/account/billing/checkout',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\BillingController::checkout
* @see app/Http/Controllers/App/BillingController.php:89
* @route '/settings/account/billing/checkout'
*/
checkout.url = (options?: RouteQueryOptions) => {
    return checkout.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\BillingController::checkout
* @see app/Http/Controllers/App/BillingController.php:89
* @route '/settings/account/billing/checkout'
*/
checkout.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: checkout.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\BillingController::checkout
* @see app/Http/Controllers/App/BillingController.php:89
* @route '/settings/account/billing/checkout'
*/
const checkoutForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: checkout.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\BillingController::checkout
* @see app/Http/Controllers/App/BillingController.php:89
* @route '/settings/account/billing/checkout'
*/
checkoutForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: checkout.url(options),
    method: 'post',
})

checkout.form = checkoutForm

const BillingController = { subscribe, processing, index, portal, changePlan, checkout }

export default BillingController