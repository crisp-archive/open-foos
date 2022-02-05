lua << EOF
require('go').setup({
  tags_options = {},
  tags_transform = 'camelcase',
})
EOF
" vim:tw=78:sw=4:ts=8:ft=lua
