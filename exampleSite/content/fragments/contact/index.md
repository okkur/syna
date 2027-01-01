+++
fragment = "content"
weight = 100

title = "Contact"
background = "light"
+++

Collect visitor inquiries and feedback with a validated contact form supporting Netlify Forms, Formspree, or custom endpoints.

<!--more-->

The `contact` fragment supports built-in Name, Email, Phone, and Message fields alongside unlimited custom and hidden fields (`fields.custom`, `fields.hidden`) with customizable validation and error messages. It also supports `contact:update` prefill via [Events]({{< ref "../docs/events" >}}), optional GDPR-gated Google reCAPTCHA (or Netlify's built-in reCAPTCHA), and submission to Netlify Forms, [Formspree](https://formspree.io), or any custom server endpoint.
