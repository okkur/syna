// From https://code.google.com/archive/p/form-serialize/
export default function serialize(form) {
  if (!form || form.nodeName !== 'FORM') {
    return;
  }
  var i,
    j,
    q = [];
  for (i = form.elements.length - 1; i >= 0; i = i - 1) {
    var el = form.elements[i];
    if (el.disabled || el.name === '') {
      continue;
    }
    var encName = encodeURIComponent(el.name);
    switch (el.nodeName) {
      case 'INPUT':
        switch (el.type) {
          case 'text':
          case 'hidden':
          case 'password':
          case 'button':
          case 'reset':
          case 'submit':
          case 'email':
          case 'tel':
          case 'url':
          case 'number':
          case 'date':
          case 'datetime-local':
          case 'month':
          case 'week':
          case 'time':
          case 'search':
          case 'range':
          case 'color':
            q.push(encName + '=' + encodeURIComponent(el.value));
            break;
          case 'checkbox':
          case 'radio':
            if (el.checked) {
              q.push(encName + '=' + encodeURIComponent(el.value));
            }
            break;
          case 'file':
            break;
        }
        break;
      case 'TEXTAREA':
        q.push(encName + '=' + encodeURIComponent(el.value));
        break;
      case 'SELECT':
        switch (el.type) {
          case 'select-one':
            q.push(encName + '=' + encodeURIComponent(el.value));
            break;
          case 'select-multiple':
            for (j = el.options.length - 1; j >= 0; j = j - 1) {
              if (el.options[j].selected) {
                q.push(encName + '=' + encodeURIComponent(el.options[j].value));
              }
            }
            break;
        }
        break;
      case 'BUTTON':
        switch (el.type) {
          case 'reset':
          case 'submit':
          case 'button':
            q.push(encName + '=' + encodeURIComponent(el.value));
            break;
        }
        break;
    }
  }
  return q.join('&');
}

export function serializeJSON(form) {
  if (!form || form.nodeName !== 'FORM') {
    return '{}';
  }
  const obj = {};
  const elements = form.querySelectorAll('input, select, textarea');
  for (let i = 0; i < elements.length; ++i) {
    const element = elements[i];
    if (element.disabled) {
      continue;
    }
    const name = element.name;
    const value = element.value;

    if (name) {
      if (element.type === 'radio') {
        if (element.checked) {
          obj[name] = value;
        }
      } else if (element.type === 'checkbox') {
        if (element.checked) {
          if (Object.prototype.hasOwnProperty.call(obj, name)) {
            if (Array.isArray(obj[name])) {
              obj[name].push(value);
            } else {
              obj[name] = [obj[name], value];
            }
          } else {
            obj[name] = value;
          }
        }
      } else if (element.nodeName === 'SELECT' && element.type === 'select-multiple') {
        obj[name] = Array.from(element.options)
          .filter((opt) => opt.selected)
          .map((opt) => opt.value);
      } else if (element.type !== 'file') {
        obj[name] = value;
      }
    }
  }

  return JSON.stringify(obj);
}
