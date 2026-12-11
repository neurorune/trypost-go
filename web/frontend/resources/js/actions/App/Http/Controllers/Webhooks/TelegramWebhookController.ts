import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../../wayfinder'
/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::handle
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
export const handle = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: handle.url(options),
    method: 'post',
})

handle.definition = {
    methods: ["post"],
    url: '//localhost/telegram/webhook',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::handle
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
handle.url = (options?: RouteQueryOptions) => {
    return handle.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::handle
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
handle.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: handle.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::handle
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
const handleForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: handle.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::handle
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
handleForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: handle.url(options),
    method: 'post',
})

handle.form = handleForm

const TelegramWebhookController = { handle }

export default TelegramWebhookController