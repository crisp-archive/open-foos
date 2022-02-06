lua << EOF
require('go').setup({
  tags_options = {'-sort'},
  tags_transform = 'camelcase',
})
EOF
" vim:tw=78:sw=4:ts=8:ft=lua
