# Why Awake?
An OSX menu bar app to let you know when an application is keeping your computer from sleeping, and force it to not sleep for a period.

This is a fork of [caseymrm/whyawake](https://github.com/caseymrm/whyawake). It never installs anything from the original repository: updates come only from releases of `trevore/whyawake`.

## Install

Build it yourself. You need Go and the Xcode Command Line Tools:

    make install

That builds `build/WhyAwake.app`, signs it ad hoc and copies it to `/Applications`. To run it at every login, select "Start at Login" from its menu.

Set `IDENTITY` to sign with a Developer ID certificate instead.

## Notifications

You get one notification when an app has kept the display awake, and so blocked the screen saver, for an hour. Change the time or turn it off under "Notify me when blocked for" in the menu. The app's own "Keep this Mac awake" never triggers it.

macOS does not let ad hoc signed apps post notifications, so those builds post them through `osascript`. They appear as "Script Editor", which is also their name under System Settings → Notifications.

For a time that is not in the menu, set the minutes yourself:

    defaults write com.github.trevore.whyawake alertMinutes -int 90

## Updates

The app checks this fork's GitHub releases once a day and asks before it installs anything. Without a Developer ID certificate it cannot verify who built a release, so an update is only as trustworthy as the GitHub account that published it.

## Screenshots

### Your Mac can sleep normally

![Can Sleep](static/cansleep.png)

### Your Mac won't sleep because a webpage is playing a video

![Can't Sleep](static/cantsleep.png)

### You have chosen to keep your Mac from sleeping for 10 minutes

![Prevented](static/prevented.png)

## Built with

* [Menuet](https://github.com/caseymrm/menuet) - build menu bar apps in Go
* [go-caffeinate](https://github.com/caseymrm/go-caffeinate) - keep your Mac from sleeping

## License

MIT

