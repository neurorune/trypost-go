import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults, validateParameters } from './../../../wayfinder'
import postingSchedule from './posting-schedule'
import insightsBd5eca from './insights'
import queue from './queue'
/**
* @see \App\Http\Controllers\Auth\SocialController::disconnect
* @see app/Http/Controllers/Auth/SocialController.php:56
* @route '/channels/{account}'
*/
export const disconnect = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: disconnect.url(args, options),
    method: 'delete',
})

disconnect.definition = {
    methods: ["delete"],
    url: '/channels/{account}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\Auth\SocialController::disconnect
* @see app/Http/Controllers/Auth/SocialController.php:56
* @route '/channels/{account}'
*/
disconnect.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return disconnect.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\SocialController::disconnect
* @see app/Http/Controllers/Auth/SocialController.php:56
* @route '/channels/{account}'
*/
disconnect.delete = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: disconnect.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\Auth\SocialController::disconnect
* @see app/Http/Controllers/Auth/SocialController.php:56
* @route '/channels/{account}'
*/
const disconnectForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: disconnect.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Auth\SocialController::disconnect
* @see app/Http/Controllers/Auth/SocialController.php:56
* @route '/channels/{account}'
*/
disconnectForm.delete = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: disconnect.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

disconnect.form = disconnectForm

/**
* @see \App\Http\Controllers\App\ChannelController::reorder
* @see app/Http/Controllers/App/ChannelController.php:70
* @route '/settings/workspace/channels/order'
*/
export const reorder = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reorder.url(options),
    method: 'put',
})

reorder.definition = {
    methods: ["put"],
    url: '/settings/workspace/channels/order',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\ChannelController::reorder
* @see app/Http/Controllers/App/ChannelController.php:70
* @route '/settings/workspace/channels/order'
*/
reorder.url = (options?: RouteQueryOptions) => {
    return reorder.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::reorder
* @see app/Http/Controllers/App/ChannelController.php:70
* @route '/settings/workspace/channels/order'
*/
reorder.put = (options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: reorder.url(options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\ChannelController::reorder
* @see app/Http/Controllers/App/ChannelController.php:70
* @route '/settings/workspace/channels/order'
*/
const reorderForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reorder.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelController::reorder
* @see app/Http/Controllers/App/ChannelController.php:70
* @route '/settings/workspace/channels/order'
*/
reorderForm.put = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: reorder.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

reorder.form = reorderForm

/**
* @see \App\Http\Controllers\App\ChannelController::publish
* @see app/Http/Controllers/App/ChannelController.php:77
* @route '/channels/{account}/publish'
*/
export const publish = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: publish.url(args, options),
    method: 'get',
})

publish.definition = {
    methods: ["get","head"],
    url: '/channels/{account}/publish',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::publish
* @see app/Http/Controllers/App/ChannelController.php:77
* @route '/channels/{account}/publish'
*/
publish.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return publish.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::publish
* @see app/Http/Controllers/App/ChannelController.php:77
* @route '/channels/{account}/publish'
*/
publish.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: publish.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::publish
* @see app/Http/Controllers/App/ChannelController.php:77
* @route '/channels/{account}/publish'
*/
publish.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: publish.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::publish
* @see app/Http/Controllers/App/ChannelController.php:77
* @route '/channels/{account}/publish'
*/
const publishForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publish.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::publish
* @see app/Http/Controllers/App/ChannelController.php:77
* @route '/channels/{account}/publish'
*/
publishForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publish.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::publish
* @see app/Http/Controllers/App/ChannelController.php:77
* @route '/channels/{account}/publish'
*/
publishForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: publish.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

publish.form = publishForm

/**
* @see \App\Http\Controllers\App\ChannelController::grid
* @see app/Http/Controllers/App/ChannelController.php:102
* @route '/channels/{account}/grid'
*/
export const grid = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: grid.url(args, options),
    method: 'get',
})

grid.definition = {
    methods: ["get","head"],
    url: '/channels/{account}/grid',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::grid
* @see app/Http/Controllers/App/ChannelController.php:102
* @route '/channels/{account}/grid'
*/
grid.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return grid.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::grid
* @see app/Http/Controllers/App/ChannelController.php:102
* @route '/channels/{account}/grid'
*/
grid.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: grid.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::grid
* @see app/Http/Controllers/App/ChannelController.php:102
* @route '/channels/{account}/grid'
*/
grid.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: grid.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::grid
* @see app/Http/Controllers/App/ChannelController.php:102
* @route '/channels/{account}/grid'
*/
const gridForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: grid.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::grid
* @see app/Http/Controllers/App/ChannelController.php:102
* @route '/channels/{account}/grid'
*/
gridForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: grid.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::grid
* @see app/Http/Controllers/App/ChannelController.php:102
* @route '/channels/{account}/grid'
*/
gridForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: grid.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

grid.form = gridForm

/**
* @see \App\Http\Controllers\App\ChannelController::calendar
* @see app/Http/Controllers/App/ChannelController.php:114
* @route '/channels/{account}/calendar/{view?}'
*/
export const calendar = (args: { account: string | number | { id: string | number }, view?: string | number } | [account: string | number | { id: string | number }, view: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: calendar.url(args, options),
    method: 'get',
})

calendar.definition = {
    methods: ["get","head"],
    url: '/channels/{account}/calendar/{view?}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::calendar
* @see app/Http/Controllers/App/ChannelController.php:114
* @route '/channels/{account}/calendar/{view?}'
*/
calendar.url = (args: { account: string | number | { id: string | number }, view?: string | number } | [account: string | number | { id: string | number }, view: string | number ], options?: RouteQueryOptions) => {
    if (Array.isArray(args)) {
        args = {
            account: args[0],
            view: args[1],
        }
    }

    args = applyUrlDefaults(args)

    validateParameters(args, [
        "view",
    ])

    const parsedArgs = {
        account: typeof args.account === 'object'
        ? args.account.id
        : args.account,
        view: args.view,
    }

    return calendar.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace('{view?}', parsedArgs.view?.toString() ?? '')
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::calendar
* @see app/Http/Controllers/App/ChannelController.php:114
* @route '/channels/{account}/calendar/{view?}'
*/
calendar.get = (args: { account: string | number | { id: string | number }, view?: string | number } | [account: string | number | { id: string | number }, view: string | number ], options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: calendar.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::calendar
* @see app/Http/Controllers/App/ChannelController.php:114
* @route '/channels/{account}/calendar/{view?}'
*/
calendar.head = (args: { account: string | number | { id: string | number }, view?: string | number } | [account: string | number | { id: string | number }, view: string | number ], options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: calendar.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::calendar
* @see app/Http/Controllers/App/ChannelController.php:114
* @route '/channels/{account}/calendar/{view?}'
*/
const calendarForm = (args: { account: string | number | { id: string | number }, view?: string | number } | [account: string | number | { id: string | number }, view: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: calendar.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::calendar
* @see app/Http/Controllers/App/ChannelController.php:114
* @route '/channels/{account}/calendar/{view?}'
*/
calendarForm.get = (args: { account: string | number | { id: string | number }, view?: string | number } | [account: string | number | { id: string | number }, view: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: calendar.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::calendar
* @see app/Http/Controllers/App/ChannelController.php:114
* @route '/channels/{account}/calendar/{view?}'
*/
calendarForm.head = (args: { account: string | number | { id: string | number }, view?: string | number } | [account: string | number | { id: string | number }, view: string | number ], options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: calendar.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

calendar.form = calendarForm

/**
* @see \App\Http\Controllers\App\ChannelController::board
* @see app/Http/Controllers/App/ChannelController.php:139
* @route '/channels/{account}/board'
*/
export const board = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: board.url(args, options),
    method: 'get',
})

board.definition = {
    methods: ["get","head"],
    url: '/channels/{account}/board',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::board
* @see app/Http/Controllers/App/ChannelController.php:139
* @route '/channels/{account}/board'
*/
board.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return board.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::board
* @see app/Http/Controllers/App/ChannelController.php:139
* @route '/channels/{account}/board'
*/
board.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: board.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::board
* @see app/Http/Controllers/App/ChannelController.php:139
* @route '/channels/{account}/board'
*/
board.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: board.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::board
* @see app/Http/Controllers/App/ChannelController.php:139
* @route '/channels/{account}/board'
*/
const boardForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: board.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::board
* @see app/Http/Controllers/App/ChannelController.php:139
* @route '/channels/{account}/board'
*/
boardForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: board.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::board
* @see app/Http/Controllers/App/ChannelController.php:139
* @route '/channels/{account}/board'
*/
boardForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: board.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

board.form = boardForm

/**
* @see \App\Http\Controllers\App\ChannelController::insights
* @see app/Http/Controllers/App/ChannelController.php:160
* @route '/channels/{account}/insights'
*/
export const insights = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: insights.url(args, options),
    method: 'get',
})

insights.definition = {
    methods: ["get","head"],
    url: '/channels/{account}/insights',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::insights
* @see app/Http/Controllers/App/ChannelController.php:160
* @route '/channels/{account}/insights'
*/
insights.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return insights.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::insights
* @see app/Http/Controllers/App/ChannelController.php:160
* @route '/channels/{account}/insights'
*/
insights.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: insights.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::insights
* @see app/Http/Controllers/App/ChannelController.php:160
* @route '/channels/{account}/insights'
*/
insights.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: insights.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::insights
* @see app/Http/Controllers/App/ChannelController.php:160
* @route '/channels/{account}/insights'
*/
const insightsForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: insights.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::insights
* @see app/Http/Controllers/App/ChannelController.php:160
* @route '/channels/{account}/insights'
*/
insightsForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: insights.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::insights
* @see app/Http/Controllers/App/ChannelController.php:160
* @route '/channels/{account}/insights'
*/
insightsForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: insights.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

insights.form = insightsForm

/**
* @see \App\Http\Controllers\App\ChannelController::settings
* @see app/Http/Controllers/App/ChannelController.php:279
* @route '/channels/{account}/settings'
*/
export const settings = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: settings.url(args, options),
    method: 'get',
})

settings.definition = {
    methods: ["get","head"],
    url: '/channels/{account}/settings',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\ChannelController::settings
* @see app/Http/Controllers/App/ChannelController.php:279
* @route '/channels/{account}/settings'
*/
settings.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return settings.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\ChannelController::settings
* @see app/Http/Controllers/App/ChannelController.php:279
* @route '/channels/{account}/settings'
*/
settings.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: settings.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::settings
* @see app/Http/Controllers/App/ChannelController.php:279
* @route '/channels/{account}/settings'
*/
settings.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: settings.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\ChannelController::settings
* @see app/Http/Controllers/App/ChannelController.php:279
* @route '/channels/{account}/settings'
*/
const settingsForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: settings.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::settings
* @see app/Http/Controllers/App/ChannelController.php:279
* @route '/channels/{account}/settings'
*/
settingsForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: settings.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\ChannelController::settings
* @see app/Http/Controllers/App/ChannelController.php:279
* @route '/channels/{account}/settings'
*/
settingsForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: settings.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

settings.form = settingsForm

const channels = {
    postingSchedule: Object.assign(postingSchedule, postingSchedule),
    disconnect: Object.assign(disconnect, disconnect),
    reorder: Object.assign(reorder, reorder),
    publish: Object.assign(publish, publish),
    grid: Object.assign(grid, grid),
    calendar: Object.assign(calendar, calendar),
    board: Object.assign(board, board),
    insights: Object.assign(insights, insightsBd5eca),
    settings: Object.assign(settings, settings),
    queue: Object.assign(queue, queue),
}

export default channels