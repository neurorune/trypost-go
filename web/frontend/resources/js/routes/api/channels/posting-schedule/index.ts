import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::show
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:18
* @route '/api/channels/{account}/posting-schedule'
*/
export const show = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/api/channels/{account}/posting-schedule',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::show
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:18
* @route '/api/channels/{account}/posting-schedule'
*/
show.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return show.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::show
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:18
* @route '/api/channels/{account}/posting-schedule'
*/
show.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::show
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:18
* @route '/api/channels/{account}/posting-schedule'
*/
show.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::show
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:18
* @route '/api/channels/{account}/posting-schedule'
*/
const showForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::show
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:18
* @route '/api/channels/{account}/posting-schedule'
*/
showForm.get = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::show
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:18
* @route '/api/channels/{account}/posting-schedule'
*/
showForm.head = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::update
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:25
* @route '/api/channels/{account}/posting-schedule'
*/
export const update = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/api/channels/{account}/posting-schedule',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::update
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:25
* @route '/api/channels/{account}/posting-schedule'
*/
update.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return update.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::update
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:25
* @route '/api/channels/{account}/posting-schedule'
*/
update.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::update
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:25
* @route '/api/channels/{account}/posting-schedule'
*/
const updateForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::update
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:25
* @route '/api/channels/{account}/posting-schedule'
*/
updateForm.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:32
* @route '/api/channels/{account}/posting-schedule/generate'
*/
export const generate = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: generate.url(args, options),
    method: 'post',
})

generate.definition = {
    methods: ["post"],
    url: '/api/channels/{account}/posting-schedule/generate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:32
* @route '/api/channels/{account}/posting-schedule/generate'
*/
generate.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return generate.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:32
* @route '/api/channels/{account}/posting-schedule/generate'
*/
generate.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: generate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:32
* @route '/api/channels/{account}/posting-schedule/generate'
*/
const generateForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: generate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:32
* @route '/api/channels/{account}/posting-schedule/generate'
*/
generateForm.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: generate.url(args, options),
    method: 'post',
})

generate.form = generateForm

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:39
* @route '/api/channels/{account}/posting-schedule/copy'
*/
export const copy = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: copy.url(args, options),
    method: 'post',
})

copy.definition = {
    methods: ["post"],
    url: '/api/channels/{account}/posting-schedule/copy',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:39
* @route '/api/channels/{account}/posting-schedule/copy'
*/
copy.url = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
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

    return copy.definition.url
            .replace('{account}', parsedArgs.account.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:39
* @route '/api/channels/{account}/posting-schedule/copy'
*/
copy.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: copy.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:39
* @route '/api/channels/{account}/posting-schedule/copy'
*/
const copyForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: copy.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Api\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/Api/ChannelPostingScheduleController.php:39
* @route '/api/channels/{account}/posting-schedule/copy'
*/
copyForm.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: copy.url(args, options),
    method: 'post',
})

copy.form = copyForm

const postingSchedule = {
    show: Object.assign(show, show),
    update: Object.assign(update, update),
    generate: Object.assign(generate, generate),
    copy: Object.assign(copy, copy),
}

export default postingSchedule