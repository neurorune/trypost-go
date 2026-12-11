import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../wayfinder'
/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::webhook
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
export const webhook = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: webhook.url(options),
    method: 'post',
})

webhook.definition = {
    methods: ["post"],
    url: '//localhost/telegram/webhook',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::webhook
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
webhook.url = (options?: RouteQueryOptions) => {
    return webhook.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::webhook
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
webhook.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: webhook.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::webhook
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
const webhookForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: webhook.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Webhooks\TelegramWebhookController::webhook
* @see app/Http/Controllers/Webhooks/TelegramWebhookController.php:23
* @route '//localhost/telegram/webhook'
*/
webhookForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: webhook.url(options),
    method: 'post',
})

webhook.form = webhookForm

const telegram = {
    webhook: Object.assign(webhook, webhook),
}

export default telegram