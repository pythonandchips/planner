# frozen_string_literal: true

# Throwaway parity check for PLAN-001: runs planner-ruby and planner-go on the same cases, with fake claude and
# gh commands, and diffs stdout, stderr, the exit status, the argv claude and gh got, and every file written.
#
#   ruby parity.rb --ruby <planner-ruby dir> --go <planner-go dir>
#
# Uses only the Ruby standard library. The known deviations listed in PLAN-001 are not tested.

require 'fileutils'
require 'json'
require 'open3'
require 'optparse'
require 'rbconfig'
require 'tmpdir'

options = {}
OptionParser.new do |opts|
  opts.banner = 'usage: ruby parity.rb --ruby <planner-ruby dir> --go <planner-go dir>'
  opts.on('--ruby DIR') { |dir| options[:ruby] = File.expand_path(dir) }
  opts.on('--go DIR') { |dir| options[:go] = File.expand_path(dir) }
end.parse!
abort 'usage: ruby parity.rb --ruby <planner-ruby dir> --go <planner-go dir>' unless options[:ruby] && options[:go]

RUBY_DIR = options[:ruby]
GO_DIR = options[:go]
SHIPPED_SKILLS = File.join(RUBY_DIR, 'lib/planner/skills')

FOLDER = 'docs/plans/202612010000-x'
ITERATION = "#{FOLDER}/ITERATION-001.md".freeze
PLAN = "#{FOLDER}/PLAN-001.md".freeze

# One case: argv, fixture files (path => content; a path ending in / is a folder), stdin, env, and an optional
# setup block run in the project dir.
Case = Struct.new(:name, :args, :files, :stdin, :env, :setup, keyword_init: true)

def kase(name, args, files: {}, stdin: '', env: {}, &setup)
  Case.new(name:, args:, files:, stdin:, env:, setup:)
end

def page(nodes, more: false) = { 'pageInfo' => { 'hasNextPage' => more }, 'nodes' => nodes }

def gh_env(view:, threads: [], reviews: [], comments: [], more_threads: false)
  pull = { 'reviewThreads' => page(threads, more: more_threads), 'reviews' => page(reviews),
           'comments' => page(comments) }
  { 'FAKE_GH_VIEW' => JSON.generate(view),
    'FAKE_GH_GRAPHQL' => JSON.generate({ 'data' => { 'repository' => { 'pullRequest' => pull } } }) }
end

def thread(path, line, comments, resolved: false, outdated: false)
  { 'isResolved' => resolved, 'isOutdated' => outdated, 'path' => path, 'line' => line,
    'comments' => page(comments) }
end

def comment(login, body, state: 'SUBMITTED')
  { 'author' => login && { 'login' => login }, 'body' => body, 'state' => state }
end

def install_shipped_skills
  FileUtils.mkdir_p('.claude/skills')
  FileUtils.cp_r(Dir["#{SHIPPED_SKILLS}/*"], '.claude/skills')
end

VIEW = { 'number' => 42, 'title' => 'Add login', 'url' => 'https://github.com/o/r/pull/42' }.freeze
FULL_PR = gh_env(
  view: VIEW,
  threads: [
    thread('lib/b.rb', 3, [comment('alice', "Rename this.\r\n\r\nPlease.  "), comment('bob', 'Agreed.')]),
    thread('lib/a.rb', 9, [comment('carol', 'Resolved one.')], resolved: true),
    thread('lib/a.rb', 7, [comment('dave', 'Outdated one.')], outdated: true),
    thread('lib/a.rb', 5, [comment('erin', 'draft', state: 'PENDING'), comment('frank', 'Sent.')]),
    thread('README.md', nil, [comment(nil, 'Add a usage section.')]),
    thread('lib/c.rb', 1, [comment('gina', '  ')])
  ],
  reviews: [{ 'author' => { 'login' => 'alice' }, 'state' => 'CHANGES_REQUESTED', 'body' => "Needs specs.\n\n> quoted" },
            { 'author' => { 'login' => 'bob' }, 'state' => 'PENDING', 'body' => 'draft' },
            { 'author' => nil, 'state' => 'APPROVED', 'body' => 'LGTM' },
            { 'author' => { 'login' => 'carol' }, 'state' => 'COMMENTED', 'body' => ' ' }],
  comments: [{ 'author' => { 'login' => 'dave' }, 'body' => 'Can we <b>ship</b> & go?' },
             { 'author' => nil, 'body' => "\n" }]
)

RUN_PLAN = "line one\n\n<b>&</b> \"quoted\" \\ back\n\n\n"

CASES = [
  # top level
  kase('no args', []),
  kase('unknown command', ['bogus']),
  kase('-v', ['-v']),

  # new
  kase('new name', ['new', 'Hello World']),
  kase('new --dir', ['new', '--dir', 'work/plans', 'Add login']),
  kase('new -d ./x', ['new', '-d', './x', 'A']),
  kase('new -d .', ['new', '-d', '.', 'A']),
  kase('new -d x/.', ['new', '-d', 'x/.', 'A']),
  kase('new no usable characters', ['new', '!!!']),
  kase('new no name', ['new']),

  # next
  kase('next folder', ['next', FOLDER], files: { ITERATION => 'brief' }),
  kase('next folder with trailing slash', ['next', "#{FOLDER}/"], files: { ITERATION => 'brief' }),
  kase('next missing folder', %w[next nope]),
  kase('next two args', ['next', FOLDER, FOLDER], files: { ITERATION => 'brief' }),

  # plan
  kase('plan iteration file', ['plan', ITERATION], files: { ITERATION => 'brief' }),
  kase('plan folder', ['plan', FOLDER], files: { ITERATION => 'one', "#{FOLDER}/ITERATION-002.md" => 'two' }),
  kase('plan missing file', ['plan', "#{FOLDER}/ITERATION-009.md"], files: { ITERATION => 'brief' }),
  kase('plan PLAN file', ['plan', PLAN], files: { PLAN => 'plan' }),
  kase('plan folder with no iteration', ['plan', FOLDER], files: { PLAN => 'plan' }),
  kase('plan claude exits 3', ['plan', ITERATION], files: { ITERATION => 'brief' }, env: { 'FAKE_CLAUDE_EXIT' => '3' }),

  # run
  kase('run file', ['run', PLAN], files: { PLAN => RUN_PLAN }),
  kase('run folder', ['run', FOLDER], files: { PLAN => RUN_PLAN, "#{FOLDER}/PLAN-002.md" => 'second' }),
  kase('run -m opus', ['run', '-m', 'opus', PLAN], files: { PLAN => RUN_PLAN }),
  kase('run --model=haiku', ['run', '--model=haiku', PLAN], files: { PLAN => RUN_PLAN }),
  kase('run --print', ['run', '--print', PLAN], files: { PLAN => RUN_PLAN }),
  kase('run -p folder', ['run', '-p', FOLDER], files: { PLAN => RUN_PLAN }),
  kase('run ITERATION file', ['run', ITERATION], files: { ITERATION => 'brief' }),
  kase('run empty model', ['run', '--model', '', PLAN], files: { PLAN => RUN_PLAN }),

  # review
  kase('review plan', ['review', PLAN], files: { PLAN => 'plan' }),
  kase('review lettered findings', ['review', "#{FOLDER}/FINDINGS-001-a.md"],
       files: { "#{FOLDER}/FINDINGS-001-a.md" => 'findings' }),
  kase('review folder with review', ['review', FOLDER], files: { PLAN => 'plan', "#{FOLDER}/REVIEW-001.md" => 'r' }),
  kase('review --lens', ['review', '--lens', 'security', PLAN], files: { PLAN => 'plan' }),
  kase('review --lens -', ['review', '--lens', '-', PLAN], files: { PLAN => 'plan' }, stdin: "big\ncontext\n\n"),
  kase('review blank lens', ['review', '-l', '  ', PLAN], files: { PLAN => 'plan' }),
  kase('review two latest files', ['review', FOLDER],
       files: { "#{FOLDER}/PLAN-002.md" => 'plan', "#{FOLDER}/FINDINGS-002.md" => 'findings', PLAN => 'old' }),

  # explore
  kase('explore iteration', ['explore', ITERATION], files: { ITERATION => 'brief' }),
  kase('explore --deep', ['explore', '--deep', ITERATION], files: { ITERATION => 'brief' }),
  kase('explore -d -m sonnet', ['explore', '-d', '-m', 'sonnet', ITERATION], files: { ITERATION => 'brief' }),
  kase('explore existing findings', ['explore', ITERATION],
       files: { ITERATION => 'brief', "#{FOLDER}/FINDINGS-001.md" => 'f', "#{FOLDER}/FINDINGS-001-a.md" => 'f' }),
  kase('explore folder without timestamp', ['explore', '--deep', 'docs/plans/plain'],
       files: { 'docs/plans/plain/ITERATION-001.md' => 'brief' }),

  # summarise
  kase('summarise plan', ['summarise', PLAN], files: { PLAN => 'plan' }),
  kase('summarise --brief', ['summarise', '--brief', 'a diagram', PLAN], files: { PLAN => 'plan' }),
  kase('summarise --brief -', ['summarise', '--brief', '-', PLAN], files: { PLAN => 'plan' },
                                                                   stdin: "a slide\ndeck\n\n"),
  kase('summarise existing summaries', ['summarise', PLAN],
       files: { PLAN => 'plan', "#{FOLDER}/SUMMARY-001.md" => 's', "#{FOLDER}/SUMMARY-001-a/" => nil }),

  # toc
  kase('toc folder', ['toc', FOLDER], files: { ITERATION => 'brief' }),
  kase('toc -m sonnet', ['toc', '-m', 'sonnet', FOLDER], files: { ITERATION => 'brief' }),
  kase('toc missing folder', %w[toc nope]),

  # skills
  kase('skills no subcommand', ['skills']),
  kase('skills bogus', %w[skills bogus]),
  kase('skills list', %w[skills list]),
  kase('skills install', %w[skills install]),
  kase('skills install --global', %w[skills install --global]),
  kase('skills install --only a,b', %w[skills install --only commit-message,writing-erb]),
  kase('skills install --only twice', %w[skills install --only commit-message --only writing-todos]),
  kase('skills install --only nope', %w[skills install --only nope]),
  kase('skills install up to date', %w[skills install]) { install_shipped_skills },
  *[["y\n", 'y'], ["n\n", 'n'], ['', 'empty']].map do |stdin, label|
    kase("skills install over a changed skill, answer #{label}", %w[skills install], stdin:) do
      install_shipped_skills
      File.write('.claude/skills/writing-erb/extra.md', 'extra')
    end
  end,

  # feedback
  kase('feedback full PR', ['feedback', FOLDER, '42'], files: { ITERATION => 'brief' }, env: FULL_PR),
  kase('feedback no comments', ['feedback', FOLDER, '42'], files: { ITERATION => 'brief' }, env: gh_env(view: VIEW)),
  kase('feedback gh failing', ['feedback', FOLDER, '42'], files: { ITERATION => 'brief' },
                                                         env: { 'FAKE_GH_STDERR' => 'not logged in' }),
  kase('feedback hasNextPage', ['feedback', FOLDER, '42'], files: { ITERATION => 'brief' },
                                                           env: gh_env(view: VIEW, more_threads: true)),
  kase('feedback bad URL', ['feedback', FOLDER, '42'], files: { ITERATION => 'brief' },
                                                       env: gh_env(view: VIEW.merge('url' => 'nonsense')))
].freeze

FAKE_CLAUDE = <<~RUBY
  #!#{RbConfig.ruby}
  require 'json'
  File.open(ENV.fetch('PARITY_LOG'), 'a') { |file| file.puts JSON.generate(['claude', *ARGV]) }
  exit Integer(ENV.fetch('FAKE_CLAUDE_EXIT', '0'))
RUBY

FAKE_GH = <<~RUBY
  #!#{RbConfig.ruby}
  require 'json'
  File.open(ENV.fetch('PARITY_LOG'), 'a') { |file| file.puts JSON.generate(['gh', *ARGV]) }
  if ENV['FAKE_GH_STDERR']
    warn ENV['FAKE_GH_STDERR']
    exit 1
  end
  puts ARGV.first == 'pr' ? ENV.fetch('FAKE_GH_VIEW') : ENV.fetch('FAKE_GH_GRAPHQL')
RUBY

def write_fakes(dir)
  FileUtils.mkdir_p(dir)
  { 'claude' => FAKE_CLAUDE, 'gh' => FAKE_GH }.each do |name, script|
    File.write(File.join(dir, name), script)
    File.chmod(0o755, File.join(dir, name))
  end
end

def setup_project(dir, kase)
  FileUtils.mkdir_p(File.join(dir, 'home'))
  kase.files.each do |path, content|
    full = File.join(dir, path)
    if path.end_with?('/')
      FileUtils.mkdir_p(full)
    else
      FileUtils.mkdir_p(File.dirname(full))
      File.write(full, content)
    end
  end
  Dir.chdir(dir) { kase.setup&.call }
end

def snapshot(dir)
  Dir.glob('**/*', File::FNM_DOTMATCH, base: dir).sort.filter_map do |path|
    full = File.join(dir, path)
    "== #{path}\n#{File.read(full)}" if File.file?(full)
  end
end

def run_case(command, kase, tmp, fakebin, label)
  dir = File.realpath(Dir.mktmpdir("#{label}-", tmp))
  setup_project(dir, kase)
  log = File.join(tmp, "#{label}-#{File.basename(dir)}.log")
  File.write(log, '')
  env = { 'HOME' => File.join(dir, 'home'), 'PATH' => "#{fakebin}:#{ENV.fetch('PATH')}", 'PWD' => dir,
          'PARITY_LOG' => log }.merge(kase.env)
  out, err, status = Open3.capture3(env, *command, *kase.args, stdin_data: kase.stdin, chdir: dir)
  result = ["exit: #{status.exitstatus.inspect}", "--- stdout\n#{out}", "--- stderr\n#{err}",
            "--- argv\n#{File.read(log)}", "--- files", *snapshot(dir)].join("\n")
  result.gsub(dir, '<PROJECT>').gsub(/\d{12}/, '<STAMP>')
end

failed = 0
Dir.mktmpdir('parity') do |tmp|
  tmp = File.realpath(tmp)
  go_bin = File.join(tmp, 'planner-go')
  system('go', 'build', '-o', go_bin, './cmd/planner', chdir: GO_DIR, exception: true)
  fakebin = File.join(tmp, 'bin')
  write_fakes(fakebin)
  # Ruby's exec replaces the process without flushing $stdout, so on a pipe the Ruby version loses what it
  # printed before handing off to claude. On a terminal it is flushed line by line; preload that behaviour.
  sync = File.join(tmp, 'sync_stdout.rb')
  File.write(sync, "$stdout.sync = true\n")
  ruby_command = [RbConfig.ruby, '-r', sync, '-I', File.join(RUBY_DIR, 'lib'), File.join(RUBY_DIR, 'exe/planner')]

  CASES.each_with_index do |kase, index|
    ruby_result = run_case(ruby_command, kase, tmp, fakebin, "ruby-#{index}")
    go_result = run_case([go_bin], kase, tmp, fakebin, "go-#{index}")
    if ruby_result == go_result
      puts "ok #{kase.name}"
      next
    end

    failed += 1
    puts "FAIL #{kase.name}"
    ruby_file = File.join(tmp, "ruby-#{index}.txt")
    go_file = File.join(tmp, "go-#{index}.txt")
    File.write(ruby_file, ruby_result)
    File.write(go_file, go_result)
    system('diff', '-u', '--label', 'ruby', '--label', 'go', ruby_file, go_file)
  end
end

puts "#{CASES.size - failed} of #{CASES.size} cases match"
exit(failed.zero? ? 0 : 1)
