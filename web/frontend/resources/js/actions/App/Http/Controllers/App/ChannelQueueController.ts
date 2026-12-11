import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ChannelQueueController::reorder
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
export const reorder = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reorder.url(args, options),
    method: 'put',
})

reorder.definition = {
    methods: ["put"],
    url: '/channels/{account}/queue/order',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\ChannelQueueController::reorder
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
reorder.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return reorder.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelQueueController::reorder
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
reorder.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reorder.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::reorder
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
const reorderForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reorder.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::reorder
* @see app/Http/Controllers/App/ChannelQueueController.php:20
* @route '/channels/{account}/queue/order'
*/
reorderForm.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reorder.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

reorder.form = reorderForm

/**
* @see \App\Http\Controllers\App\ChannelQueueController::moveToSlot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
export const moveToSlot = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: moveToSlot.url(args, options),
    method: 'put',
})

moveToSlot.definition = {
    methods: ["put"],
    url: '/channels/{account}/queue/slot',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\ChannelQueueController::moveToSlot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
moveToSlot.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return moveToSlot.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelQueueController::moveToSlot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
moveToSlot.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: moveToSlot.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::moveToSlot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
const moveToSlotForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: moveToSlot.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelQueueController::moveToSlot
* @see app/Http/Controllers/App/ChannelQueueController.php:30
* @route '/channels/{account}/queue/slot'
*/
moveToSlotForm.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: moveToSlot.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

moveToSlot.form = moveToSlotForm

const ChannelQueueController = { reorder, moveToSlot }

export default ChannelQueueController