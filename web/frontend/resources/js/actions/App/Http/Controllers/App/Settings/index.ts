import ProfileController from './ProfileController'
import PreferencesController from './PreferencesController'
import PasswordController from './PasswordController'
import SessionController from './SessionController'
import ConnectedAccountController from './ConnectedAccountController'
import NotificationPreferenceController from './NotificationPreferenceController'

const Settings = {
    ProfileController: Object.assign(ProfileController, ProfileController),
    PreferencesController: Object.assign(PreferencesController, PreferencesController),
    PasswordController: Object.assign(PasswordController, PasswordController),
    SessionController: Object.assign(SessionController, SessionController),
    ConnectedAccountController: Object.assign(ConnectedAccountController, ConnectedAccountController),
    NotificationPreferenceController: Object.assign(NotificationPreferenceController, NotificationPreferenceController),
}

export default Settings