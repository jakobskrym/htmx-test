INSERT INTO articles (slug, title, description, author, content) VALUES (
    'd2-native-icons',
    'D2 Native Icon Support',
    'Learn how to use D2''s built-in icon functionality with local assets',
    'Corey',
    '# D2 Native Icon Support

D2 has powerful built-in support for icons. You can use our simplified syntax with colons (`:icon-name:`) and it will automatically convert to D2''s native `icon` property.

## Example with Company Logos

```d2
direction: right

github: GitHub :logo-github.com: {
  style: {
    font-color: green
    font-size: 30
  }
}

aws: AWS :logo-aws.com: {
  style: {
    font-color: orange
    font-size: 30
  }
}

github -> aws: Deploy {
  style: {
    animated: true
    font-size: 20
  }
}
```

## Full AWS Lambda Deployment Example

Here''s a complete GitHub Actions workflow deploying to AWS Lambda:

```d2
direction: right

github: GitHub :logo-github.com: {
  style: {
    font-color: green
    font-size: 30
  }
}

github_actions: GitHub Actions {
  lambda_action: Lambda Action {
    style.multiple: true
  }
  style: {
    stroke: blue
    font-color: purple
    stroke-dash: 3
    fill: white
  }
}

aws: AWS Cloud VPC :logo-aws.com: {
  style: {
    font-color: purple
    fill: white
    opacity: 0.5
  }
  lambda01: Lambda01 {
    shape: parallelogram
    style.fill: "#B6DDF6"
  }
  lambda02: Lambda02 {
    shape: parallelogram
    style.fill: "#B6DDF6"
  }
  lambda03: Lambda03 {
    shape: parallelogram
    style.fill: "#B6DDF6"
  }
}

github -> github_actions: GitHub Action Flow {
  style: {
    animated: true
    font-size: 20
  }
}
github_actions -> aws.lambda01: Update Lambda {
  style: {
    animated: true
    font-size: 20
  }
}
github_actions -> aws.lambda02: Update Lambda {
  style: {
    animated: true
    font-size: 20
  }
}
github_actions -> aws.lambda03: Update Lambda {
  style: {
    animated: true
    font-size: 20
  }
}
```

## How It Works

The syntax `:logo-name:` or `:country-code:` gets automatically converted to D2''s native icon property:

- `:logo-github.com:` → `icon: http://localhost:4000/assets/icons/github.com.svg`
- `:country-se:` → `icon: http://localhost:4000/assets/flags/1x1/se.svg`

This way, D2 handles all the rendering natively with proper positioning and sizing!

## Supported Icon Types

- **Company Logos**: Use `:logo-company.com:` format (e.g., `:logo-github.com:`, `:logo-aws.com:`)
- **Country Flags**: Use `:country-XX:` format (e.g., `:country-se:`, `:country-us:`)
- **Custom Icons**: Use `:name-icon:` format (e.g., `:concert-icon:`)

Place your logo/icon files in:
- `content/assets/icons/` for logos and custom icons
- `content/assets/flags/1x1/` for country flags
'
);
