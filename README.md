# gh-ap

add Issue or Pull Request to Project(v2)

## Usage

```bash
gh ap
```

### Optional Args

```bash
gh ap --help
  -R string
        Select another repository using the OWNER/REPO format
  -field value
        Field value in 'FieldName=Value' format (can be specified multiple times)
  -issue int
        Issue Number
  -pr int
        PullRequest Number
  -project string
        Project Name
  -project-id int
        Project Number (the number shown in the project URL)
  -repo string
        Select another repository using the OWNER/REPO format
```

- Specified Repository(Optional)

```bash
gh ap -R owner/repo -pr ${pullRequestNumber}
```

- Specified Issue Number(Optional)

```bash
gh ap -issue ${issueNumber}
```

- Specified PullRequest Number(Optional)

```bash
gh ap -pr ${pullRequestNumber}
```

- Specified Project Name(Optional)

```bash
gh ap -project "My Project"
```

- Specified Project Number(Optional)

```bash
gh ap -project-id 1
```

Note: `-project` and `-project-id` cannot be used together.

- Specified Field Values(Optional)

Set custom field values directly without interactive prompts. Can be specified multiple times for multiple fields.

```bash
gh ap -issue 123 -field "Status=Done" -field "Priority=High"
```

Supported field types: Text, Date(`YYYY-MM-DD`), Number, Single Select, Iteration

### Output

After adding the item and updating fields, the current state of the project item is printed.

```
Project: individual-project (#2) https://github.com/users/swfz/projects/2
Item: PullRequest #41 feat: something https://github.com/swfz/repo/pull/41
Fields:
  Title: feat: something
  Status: Review
  Point: 1
  Month: 2026-10-01
  Iteration: 2026-10 (2026-10-01)
```

## Demo

![demo](demo.gif)

## Requirement

require `project` permission

If you do not have Project permission, please use the following command to add the scope

```bash
gh auth login --scopes 'project'
```

## Feature
- Add Issue or PullRequest to GitHub ProjectV2
  - Current branch Pull Request
  - PullRequest
  - Issue
- Custom Field Update

## install

```shell
gh extension install swfz/gh-ap
```

We will update it in an interactive format.
