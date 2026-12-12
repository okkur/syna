+++
fragment = "embed"
weight = 130

title = "To test the dropdown"
responsive = false
size = "100"

media = '''
<div class="input-group">
  <div class="input-group-prepend">
    <div class="btn btn-dark dropdown-toggle" data-input="currency" data-value="usd">$</div>
    <div class="dropdown-menu currency-menu">
      <div class="dropdown-item" data-value="usd">$</div>
      <div class="dropdown-item" data-value="eur">€</div>
      <div class="dropdown-item" data-value="cad">CA$</div>
    </div>
  </div>
</div>
'''
+++
