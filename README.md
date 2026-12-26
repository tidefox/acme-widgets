# acme-widgets

A burner project for trying Hyperion end to end. Nothing here matters.

`make verify` runs gofmt, vet and the tests.

## API

- `Price`: the price of a quantity, in cents.
- `ParseOrder`: an order from text, one item per line.
- `Text`: an order written back as the text `ParseOrder` reads.
- `Total`: the price of an order, in cents.
- `Receipt`: an order as aligned text, with its total.
- `Merge`: two orders as one, with the quantities of shared names added.
- `Split`: an order cut into orders that each hold at most a given number of widgets.
- `Count`: how many widgets an order holds.
- `Sorted`: a copy of an order with its lines in name order.
- `Find`: the line of an order with a given name, and whether there is one.
- `Diff`: the lines added, removed or given another quantity between two orders, compared by name.
- `Without`: a copy of an order without the line of a given name.
- `Rename`: a copy of an order with one line under another name.
- `Largest`: the line of an order with the most widgets, and whether there is one.
- `Top`: the lines of an order with the most widgets, largest first.
- `Stats`: the smallest, largest and median quantity of an order, and its number of lines.
- `Scale`: a copy of an order with every quantity multiplied.
- `AtLeast`: a copy of an order with only the lines of at least a given quantity.
- `Smallest`: the line of an order with the fewest widgets, and whether there is one.
- `Names`: the names of an order's lines, in the order of the lines.
- `NonEmpty`: a copy of an order without the lines of quantity 0.
- `Equal`: whether two orders hold the same lines, in any order.
- `CSV`: an order written as CSV, with a header row.
- `ParseCSV`: an order read back from that CSV.
- `Pack`: how many boxes of each size hold an order, with the least empty space and then the fewest boxes.
