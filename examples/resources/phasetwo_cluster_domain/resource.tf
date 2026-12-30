resource "phasetwo_cluster_domain" "auth" {
  cluster_id = phasetwo_cluster.main.id
  host       = "auth.example.com"
}

# Phase Two validates the domain by DNS. Create the records it asks for — here with the AWS
# provider, but any DNS provider works. domain_records is only known once the domain exists, so
# apply the domain first (terraform apply -target=phasetwo_cluster_domain.auth), then the rest.
#
# Some certificates are validated without DNS validation records. Then
# validation_records_required is false, domain_records is empty, and this for_each creates
# nothing; only the hostname's CNAME to the cluster is needed. An existing domain can switch
# to this: its domain_records become empty, and the next plan destroys the validation records
# created here. That is expected, and harmless.
resource "aws_route53_record" "validation" {
  for_each = {
    for record in phasetwo_cluster_domain.auth.domain_records : record.name => record
  }

  zone_id = var.zone_id
  name    = each.value.name
  type    = each.value.type
  records = [each.value.value]
  ttl     = 60
}

# Waiting for the certificate is off by default, because issuance depends on the DNS records
# above. Do it in a separate resource that depends on them, or simply apply twice.
output "certificate_status" {
  value = phasetwo_cluster_domain.auth.certificate_status
}
