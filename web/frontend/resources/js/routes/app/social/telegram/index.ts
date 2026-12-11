import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\Auth\TelegramController::connect
* @see app/Http/Controllers/Auth/TelegramController.php:24
* @route '/connect/telegram'
*/
export const connect = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: connect.url(options),
    method: 'post',
})

connect.definition = {
    methods: ["post"],
    url: '/connect/telegram',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\Auth\TelegramController::connect
* @see app/Http/Controllers/Auth/TelegramController.php:24
* @route '/connect/telegram'
*/
connect.url = (options?: RouteQueryOptions) => {
    return connect.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\Auth\TelegramController::connect
* @see app/Http/Controllers/Auth/TelegramController.php:24
* @route '/connect/telegram'
*/
connect.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: connect.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Auth\TelegramController::connect
* @see app/Http/Controllers/Auth/TelegramController.php:24
* @route '/connect/telegram'
*/
const connectForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: connect.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\Auth\TelegramController::connect
* @see app/Http/Controllers/Auth/TelegramController.php:24
* @route '/connect/telegram'
*/
connectForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: connect.url(options),
    method: 'post',
})

connect.form = connectForm

const telegram = {
    connect: Object.assign(connect, connect),
}

export default telegram