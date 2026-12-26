# Changelog

- Say how an order's quantities are spread with `Order.Stats`.
- List what changed between two orders with `Order.Diff`.
- Cut an order into orders that each hold at most a given number of widgets with `Order.Split`.
- Write an order back as the text `ParseOrder` reads with `Order.Text`.
- Find the line of an order with the most widgets with `Order.Largest`.
- Remove one line from an order by name with `Order.Without`.
- Find one line of an order by its name with `Order.Find`.
- List an order's lines in name order with `Order.Sorted`.
- Count the widgets in an order.
- Hyperion may run two lanes at once.
- Merge two orders into one, adding the quantities of shared names.
- Parse, price and print orders with several lines.
- Take 10% off orders of 100 widgets or more.
- Raise UnitPrice from 250 to 300 cents.
- Hyperion arms squash auto-merge and lets a lane run the Go checks.
- CODEOWNERS names who approves the files that steer agents.
- Hyperion asks the owner to review its pull requests.
- CI checks that the README lists the API.
