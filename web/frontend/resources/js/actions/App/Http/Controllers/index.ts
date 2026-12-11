import Webhooks from './Webhooks'
import Api from './Api'
import WellKnownController from './WellKnownController'
import Auth from './Auth'
import App from './App'
import FaviconController from './FaviconController'

const Controllers = {
    Webhooks: Object.assign(Webhooks, Webhooks),
    Api: Object.assign(Api, Api),
    WellKnownController: Object.assign(WellKnownController, WellKnownController),
    Auth: Object.assign(Auth, Auth),
    App: Object.assign(App, App),
    FaviconController: Object.assign(FaviconController, FaviconController),
}

export default Controllers