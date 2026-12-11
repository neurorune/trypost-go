import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:29
* @route '/channels/{account}/posting-schedule/generate'
*/
export const generate = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: generate.url(args, options),
    method: 'post',
})

generate.definition = {
    methods: ["post"],
    url: '/channels/{account}/posting-schedule/generate',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:29
* @route '/channels/{account}/posting-schedule/generate'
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
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:29
* @route '/channels/{account}/posting-schedule/generate'
*/
generate.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: generate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:29
* @route '/channels/{account}/posting-schedule/generate'
*/
const generateForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: generate.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::generate
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:29
* @route '/channels/{account}/posting-schedule/generate'
*/
generateForm.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: generate.url(args, options),
    method: 'post',
})

generate.form = generateForm

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::update
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:20
* @route '/channels/{account}/posting-schedule'
*/
export const update = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/channels/{account}/posting-schedule',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::update
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:20
* @route '/channels/{account}/posting-schedule'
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
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::update
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:20
* @route '/channels/{account}/posting-schedule'
*/
update.put = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::update
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:20
* @route '/channels/{account}/posting-schedule'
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
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::update
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:20
* @route '/channels/{account}/posting-schedule'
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
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:38
* @route '/channels/{account}/posting-schedule/copy'
*/
export const copy = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: copy.url(args, options),
    method: 'post',
})

copy.definition = {
    methods: ["post"],
    url: '/channels/{account}/posting-schedule/copy',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:38
* @route '/channels/{account}/posting-schedule/copy'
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
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:38
* @route '/channels/{account}/posting-schedule/copy'
*/
copy.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: copy.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:38
* @route '/channels/{account}/posting-schedule/copy'
*/
const copyForm = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: copy.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\ChannelPostingScheduleController::copy
* @see app/Http/Controllers/App/ChannelPostingScheduleController.php:38
* @route '/channels/{account}/posting-schedule/copy'
*/
copyForm.post = (args: { account: string | number | { id: string | number } } | [account: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: copy.url(args, options),
    method: 'post',
})

copy.form = copyForm

const postingSchedule = {
    generate: Object.assign(generate, generate),
    update: Object.assign(update, update),
    copy: Object.assign(copy, copy),
}

export default postingSchedule