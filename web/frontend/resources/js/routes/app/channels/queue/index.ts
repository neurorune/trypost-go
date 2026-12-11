import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ChannelQueueController::order
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
export const order = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: order.url(args, options),
    method: 'put',
})

order.definition = {
    methods: ["put"],
    url: '/channels/{account}/queue/order',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\ChannelQueueController::order
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
order.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return order.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelQueueController::order
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
order.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: order.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::order
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
const orderForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: order.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::order
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
orderForm.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: order.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

order.form = orderForm

/**
* @see \App\Http\Controllers\App\ChannelQueueController::slot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
export const slot = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: slot.url(args, options),
    method: 'put',
})

slot.definition = {
    methods: ["put"],
    url: '/channels/{account}/queue/slot',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\ChannelQueueController::slot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
slot.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { account: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { account: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            account: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
    }

    return slot.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelQueueController::slot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
slot.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: slot.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::slot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
const slotForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: slot.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::slot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
slotForm.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: slot.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

slot.form = slotForm

const queue = {
    order: Object.assign(order, order),
    slot: Object.assign(slot, slot),
}

export default queue