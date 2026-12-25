# Changelog

## 1.0.0 (2026-12-25)


### Features

* add CI workflow and new test packages ([f5bb64e](https://github.com/j0hax/mmbridge/commit/f5bb64e0e0f26b5ca87d8d58de9c9be83aa5a9f2))
* add GitHub Actions CI workflow ([b2bbc62](https://github.com/j0hax/mmbridge/commit/b2bbc62b58a8ecd1b7562661f583d54e87c88b0e))
* **config:** make RCON password optional ([1c2a82b](https://github.com/j0hax/mmbridge/commit/1c2a82be0be5b98ec417655771e55bdd318bf656))
* **config:** make server message relaying optional ([014f013](https://github.com/j0hax/mmbridge/commit/014f013f2703b7614d50e3fc58fcd0fcf1b5b5ca))
* **formatting:** implement two-way Minecraft formatting ([8cba26d](https://github.com/j0hax/mmbridge/commit/8cba26da09fb07b2cb6437f7e4b3f90adcef4d84))
* **formatting:** strip Minecraft color codes ([b26d307](https://github.com/j0hax/mmbridge/commit/b26d30725a93a20c191096836cd312a223ab5df6))
* **logtail:** add "burned to a crisp" death message ([ee73b4d](https://github.com/j0hax/mmbridge/commit/ee73b4d1760e4756cf776ed14dfbb63fc48ddd39))
* **logtail:** add more death messages ([69f2922](https://github.com/j0hax/mmbridge/commit/69f2922a452afd7c721c80e8763deda13c0569a3))
* **logtail:** add structured logging ([1abfaab](https://github.com/j0hax/mmbridge/commit/1abfaabfc203a81ae37d2b555cea0991a7243927))
* **logtail:** support goal and challenge advancements ([8502955](https://github.com/j0hax/mmbridge/commit/8502955921d7089f6703894af468e97e5fc0eb88))
* **matrix:** add mention formatting and reply handling ([9fe0c13](https://github.com/j0hax/mmbridge/commit/9fe0c13846dbbb884c4ab40e03dc69d6fe8bb645))
* **matrix:** set ghost presence dynamically ([ec74ae0](https://github.com/j0hax/mmbridge/commit/ec74ae0690d0ef1d7ea2401830cdb78ae4fb69f2))
* **matrix:** update ghost avatars on demand ([9cd9ea5](https://github.com/j0hax/mmbridge/commit/9cd9ea51bd5e12861d38f6d4cdc3f5729c027638))
* **matrix:** upload ghost profile pictures ([9b0fa28](https://github.com/j0hax/mmbridge/commit/9b0fa285db1f3dd580d562d5e578b7ceda2d72b8))
* **mojang:** implement basic Mojang API client ([b96d0f7](https://github.com/j0hax/mmbridge/commit/b96d0f7660d01f7cafdeccc718b86e8a900c9da8))
* **nix:** allow RCON password as plain string ([87de4a8](https://github.com/j0hax/mmbridge/commit/87de4a8ac8a6e715140ba1ece195032981c76340))
* **rcon:** implement custom packet type ([0570afe](https://github.com/j0hax/mmbridge/commit/0570afe7a1ea716e515a99cdbf8c150f68d87b89))
* support FIFO command transport ([1c0cee3](https://github.com/j0hax/mmbridge/commit/1c0cee319ecbda39e90e17c01aacd184b0ffbc8f))


### Bug Fixes

* **bridge:** change green color ([8edce4b](https://github.com/j0hax/mmbridge/commit/8edce4b862f8c9f7cb283fb4a335bcbe551b312c))
* **bridge:** correct tellraw hover_event JSON ([004e350](https://github.com/j0hax/mmbridge/commit/004e35012905fe483213c21e13f45d3557831342))
* correct error handling logic ([9152d7c](https://github.com/j0hax/mmbridge/commit/9152d7cfd0887ac61459c676ff8fcbf11b43841d))
* handle multi-byte UTF-8 runes in MinecraftToMarkdown formatting parser ([b2bbc62](https://github.com/j0hax/mmbridge/commit/b2bbc62b58a8ecd1b7562661f583d54e87c88b0e))
* improve logging, strings, and UX ([fb0effa](https://github.com/j0hax/mmbridge/commit/fb0effae444089ea03bebcfd0b2f935e3ab90d96))
* **logtail:** handle log rotation gracefully ([d5dced2](https://github.com/j0hax/mmbridge/commit/d5dced2368cd9fca2f06e46a4ecc7dd6bd3af13a))
* **logtail:** parse 26.3 System Chat log lines ([cabe703](https://github.com/j0hax/mmbridge/commit/cabe703babf5a793e8630bd03a7798717a480562))
* **logtail:** skip empty log lines ([79daf5b](https://github.com/j0hax/mmbridge/commit/79daf5b152a4e7c7ab6abadf076adfdbb5df7ca8))
* **matrix:** match mentions case-insensitively on word boundaries ([a068c77](https://github.com/j0hax/mmbridge/commit/a068c774d005095a52a993358b1a8e017d670966))
* **matrix:** only set avatar if none exists ([9b8ae1a](https://github.com/j0hax/mmbridge/commit/9b8ae1abe54765ba26fbd7f58043c61dc89d6669))
* **mojang:** correct avatar cropping ([c38f2fa](https://github.com/j0hax/mmbridge/commit/c38f2fa00d808065f11f2d65567b1baae4983d8c))
* **mojang:** include outer skin layer by default ([acc3d84](https://github.com/j0hax/mmbridge/commit/acc3d845683d0bc126c0fd5a85b7ca9fb162b72d))
* **mojang:** rescale faces to 1024x1024 ([a375365](https://github.com/j0hax/mmbridge/commit/a3753650c491e605ed86044b1bdaa32f7fb4dfbb))
* **nix:** correct generated YAML ([358d425](https://github.com/j0hax/mmbridge/commit/358d42537cf9813193f63fd3a86e21c6de8f4af4))
* **nix:** correct package option type ([8628d23](https://github.com/j0hax/mmbridge/commit/8628d237698e5dc39cca5099c3ee2a1fcb6bcdb9))
* **nix:** correct users and formatting ([3353be6](https://github.com/j0hax/mmbridge/commit/3353be64cc4bcd57ff12619016668a06d3c53b34))
* **nix:** set user to minecraft ([8b4d585](https://github.com/j0hax/mmbridge/commit/8b4d585c7c797bcb8fc2eae9d500827614ce6ed2))
* **nix:** switch service user to minecraft ([69e03f6](https://github.com/j0hax/mmbridge/commit/69e03f6c2e5bd04c57c97dba88da63c968c09feb))
* update vendorHash and build with GOEXPERIMENT=jsonv2 ([#3](https://github.com/j0hax/mmbridge/issues/3)) ([3a011ff](https://github.com/j0hax/mmbridge/commit/3a011ff7d01ff21eafc41b5f20858f027c27c301))
