import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../../wayfinder'
/**
* @see \App\Http\Controllers\App\WebhookController::index
* @see app/Http/Controllers/App/WebhookController.php:27
* @route '/settings/workspace/webhooks'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/webhooks',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WebhookController::index
* @see app/Http/Controllers/App/WebhookController.php:27
* @route '/settings/workspace/webhooks'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::index
* @see app/Http/Controllers/App/WebhookController.php:27
* @route '/settings/workspace/webhooks'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WebhookController::index
* @see app/Http/Controllers/App/WebhookController.php:27
* @route '/settings/workspace/webhooks'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WebhookController::index
* @see app/Http/Controllers/App/WebhookController.php:27
* @route '/settings/workspace/webhooks'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WebhookController::index
* @see app/Http/Controllers/App/WebhookController.php:27
* @route '/settings/workspace/webhooks'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WebhookController::index
* @see app/Http/Controllers/App/WebhookController.php:27
* @route '/settings/workspace/webhooks'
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
* @see \App\Http\Controllers\App\WebhookController::store
* @see app/Http/Controllers/App/WebhookController.php:55
* @route '/settings/workspace/webhooks'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/settings/workspace/webhooks',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WebhookController::store
* @see app/Http/Controllers/App/WebhookController.php:55
* @route '/settings/workspace/webhooks'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::store
* @see app/Http/Controllers/App/WebhookController.php:55
* @route '/settings/workspace/webhooks'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::store
* @see app/Http/Controllers/App/WebhookController.php:55
* @route '/settings/workspace/webhooks'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::store
* @see app/Http/Controllers/App/WebhookController.php:55
* @route '/settings/workspace/webhooks'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\App\WebhookController::show
* @see app/Http/Controllers/App/WebhookController.php:43
* @route '/settings/workspace/webhooks/{webhook}'
*/
export const show = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/settings/workspace/webhooks/{webhook}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\App\WebhookController::show
* @see app/Http/Controllers/App/WebhookController.php:43
* @route '/settings/workspace/webhooks/{webhook}'
*/
show.url = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { webhook: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { webhook: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            webhook: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        webhook: typeof args.webhook === 'object'
        ? args.webhook.id
        : args.webhook,
    }

    return show.definition.url
            .replace('{webhook}', parsedArgs.webhook.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::show
* @see app/Http/Controllers/App/WebhookController.php:43
* @route '/settings/workspace/webhooks/{webhook}'
*/
show.get = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WebhookController::show
* @see app/Http/Controllers/App/WebhookController.php:43
* @route '/settings/workspace/webhooks/{webhook}'
*/
show.head = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\App\WebhookController::show
* @see app/Http/Controllers/App/WebhookController.php:43
* @route '/settings/workspace/webhooks/{webhook}'
*/
const showForm = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WebhookController::show
* @see app/Http/Controllers/App/WebhookController.php:43
* @route '/settings/workspace/webhooks/{webhook}'
*/
showForm.get = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\App\WebhookController::show
* @see app/Http/Controllers/App/WebhookController.php:43
* @route '/settings/workspace/webhooks/{webhook}'
*/
showForm.head = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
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
* @see \App\Http\Controllers\App\WebhookController::update
* @see app/Http/Controllers/App/WebhookController.php:72
* @route '/settings/workspace/webhooks/{webhook}'
*/
export const update = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

update.definition = {
    methods: ["put"],
    url: '/settings/workspace/webhooks/{webhook}',
} satisfies RouteDefinition<["put"]>

/**
* @see \App\Http\Controllers\App\WebhookController::update
* @see app/Http/Controllers/App/WebhookController.php:72
* @route '/settings/workspace/webhooks/{webhook}'
*/
update.url = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { webhook: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { webhook: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            webhook: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        webhook: typeof args.webhook === 'object'
        ? args.webhook.id
        : args.webhook,
    }

    return update.definition.url
            .replace('{webhook}', parsedArgs.webhook.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::update
* @see app/Http/Controllers/App/WebhookController.php:72
* @route '/settings/workspace/webhooks/{webhook}'
*/
update.put = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'put'> => ({
    url: update.url(args, options),
    method: 'put',
})

/**
* @see \App\Http\Controllers\App\WebhookController::update
* @see app/Http/Controllers/App/WebhookController.php:72
* @route '/settings/workspace/webhooks/{webhook}'
*/
const updateForm = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: update.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'PUT',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::update
* @see app/Http/Controllers/App/WebhookController.php:72
* @route '/settings/workspace/webhooks/{webhook}'
*/
updateForm.put = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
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
* @see \App\Http\Controllers\App\WebhookController::sendTest
* @see app/Http/Controllers/App/WebhookController.php:90
* @route '/settings/workspace/webhooks/{webhook}/send-test'
*/
export const sendTest = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: sendTest.url(args, options),
    method: 'post',
})

sendTest.definition = {
    methods: ["post"],
    url: '/settings/workspace/webhooks/{webhook}/send-test',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WebhookController::sendTest
* @see app/Http/Controllers/App/WebhookController.php:90
* @route '/settings/workspace/webhooks/{webhook}/send-test'
*/
sendTest.url = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { webhook: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { webhook: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            webhook: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        webhook: typeof args.webhook === 'object'
        ? args.webhook.id
        : args.webhook,
    }

    return sendTest.definition.url
            .replace('{webhook}', parsedArgs.webhook.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::sendTest
* @see app/Http/Controllers/App/WebhookController.php:90
* @route '/settings/workspace/webhooks/{webhook}/send-test'
*/
sendTest.post = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: sendTest.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::sendTest
* @see app/Http/Controllers/App/WebhookController.php:90
* @route '/settings/workspace/webhooks/{webhook}/send-test'
*/
const sendTestForm = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: sendTest.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::sendTest
* @see app/Http/Controllers/App/WebhookController.php:90
* @route '/settings/workspace/webhooks/{webhook}/send-test'
*/
sendTestForm.post = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: sendTest.url(args, options),
    method: 'post',
})

sendTest.form = sendTestForm

/**
* @see \App\Http\Controllers\App\WebhookController::rotateSecret
* @see app/Http/Controllers/App/WebhookController.php:109
* @route '/settings/workspace/webhooks/{webhook}/rotate-secret'
*/
export const rotateSecret = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: rotateSecret.url(args, options),
    method: 'post',
})

rotateSecret.definition = {
    methods: ["post"],
    url: '/settings/workspace/webhooks/{webhook}/rotate-secret',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WebhookController::rotateSecret
* @see app/Http/Controllers/App/WebhookController.php:109
* @route '/settings/workspace/webhooks/{webhook}/rotate-secret'
*/
rotateSecret.url = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { webhook: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { webhook: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            webhook: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        webhook: typeof args.webhook === 'object'
        ? args.webhook.id
        : args.webhook,
    }

    return rotateSecret.definition.url
            .replace('{webhook}', parsedArgs.webhook.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::rotateSecret
* @see app/Http/Controllers/App/WebhookController.php:109
* @route '/settings/workspace/webhooks/{webhook}/rotate-secret'
*/
rotateSecret.post = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: rotateSecret.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::rotateSecret
* @see app/Http/Controllers/App/WebhookController.php:109
* @route '/settings/workspace/webhooks/{webhook}/rotate-secret'
*/
const rotateSecretForm = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: rotateSecret.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::rotateSecret
* @see app/Http/Controllers/App/WebhookController.php:109
* @route '/settings/workspace/webhooks/{webhook}/rotate-secret'
*/
rotateSecretForm.post = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: rotateSecret.url(args, options),
    method: 'post',
})

rotateSecret.form = rotateSecretForm

/**
* @see \App\Http\Controllers\App\WebhookController::replay
* @see app/Http/Controllers/App/WebhookController.php:121
* @route '/settings/workspace/webhooks/{webhook}/logs/{webhookLog}/replay'
*/
export const replay = (args: { webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } } | [webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: replay.url(args, options),
    method: 'post',
})

replay.definition = {
    methods: ["post"],
    url: '/settings/workspace/webhooks/{webhook}/logs/{webhookLog}/replay',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\App\WebhookController::replay
* @see app/Http/Controllers/App/WebhookController.php:121
* @route '/settings/workspace/webhooks/{webhook}/logs/{webhookLog}/replay'
*/
replay.url = (args: { webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } } | [webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } ], options?: RouteQueryOptions) => {
    if (Array.isArray(args)) {
        args = {
            webhook: args[0],
            webhookLog: args[1],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        webhook: typeof args.webhook === 'object'
        ? args.webhook.id
        : args.webhook,
        webhookLog: typeof args.webhookLog === 'object'
        ? args.webhookLog.id
        : args.webhookLog,
    }

    return replay.definition.url
            .replace('{webhook}', parsedArgs.webhook.toString())
            .replace('{webhookLog}', parsedArgs.webhookLog.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::replay
* @see app/Http/Controllers/App/WebhookController.php:121
* @route '/settings/workspace/webhooks/{webhook}/logs/{webhookLog}/replay'
*/
replay.post = (args: { webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } } | [webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: replay.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::replay
* @see app/Http/Controllers/App/WebhookController.php:121
* @route '/settings/workspace/webhooks/{webhook}/logs/{webhookLog}/replay'
*/
const replayForm = (args: { webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } } | [webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: replay.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::replay
* @see app/Http/Controllers/App/WebhookController.php:121
* @route '/settings/workspace/webhooks/{webhook}/logs/{webhookLog}/replay'
*/
replayForm.post = (args: { webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } } | [webhook: string | number | { id: string | number }, webhookLog: string | number | { id: string | number } ], options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: replay.url(args, options),
    method: 'post',
})

replay.form = replayForm

/**
* @see \App\Http\Controllers\App\WebhookController::destroy
* @see app/Http/Controllers/App/WebhookController.php:137
* @route '/settings/workspace/webhooks/{webhook}'
*/
export const destroy = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

destroy.definition = {
    methods: ["delete"],
    url: '/settings/workspace/webhooks/{webhook}',
} satisfies RouteDefinition<["delete"]>

/**
* @see \App\Http\Controllers\App\WebhookController::destroy
* @see app/Http/Controllers/App/WebhookController.php:137
* @route '/settings/workspace/webhooks/{webhook}'
*/
destroy.url = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { webhook: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { webhook: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            webhook: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        webhook: typeof args.webhook === 'object'
        ? args.webhook.id
        : args.webhook,
    }

    return destroy.definition.url
            .replace('{webhook}', parsedArgs.webhook.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\App\WebhookController::destroy
* @see app/Http/Controllers/App/WebhookController.php:137
* @route '/settings/workspace/webhooks/{webhook}'
*/
destroy.delete = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteDefinition<'delete'> => ({
    url: destroy.url(args, options),
    method: 'delete',
})

/**
* @see \App\Http\Controllers\App\WebhookController::destroy
* @see app/Http/Controllers/App/WebhookController.php:137
* @route '/settings/workspace/webhooks/{webhook}'
*/
const destroyForm = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

/**
* @see \App\Http\Controllers\App\WebhookController::destroy
* @see app/Http/Controllers/App/WebhookController.php:137
* @route '/settings/workspace/webhooks/{webhook}'
*/
destroyForm.delete = (args: { webhook: string | number | { id: string | number } } | [webhook: string | number | { id: string | number } ] | string | number | { id: string | number }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: destroy.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'DELETE',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'post',
})

destroy.form = destroyForm

const webhooks = {
    index: Object.assign(index, index),
    store: Object.assign(store, store),
    show: Object.assign(show, show),
    update: Object.assign(update, update),
    sendTest: Object.assign(sendTest, sendTest),
    rotateSecret: Object.assign(rotateSecret, rotateSecret),
    replay: Object.assign(replay, replay),
    destroy: Object.assign(destroy, destroy),
}

export default webhooks