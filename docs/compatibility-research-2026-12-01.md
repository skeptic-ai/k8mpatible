# Compatibility audit — 2026-12-01

Audit of all 23 tracked definitions. Release-specific source quotations and limitations appear below.
The checker returns NotCompatible outside an existing positive range; that does not establish observed breakage. Minor-level edges may project a patch-specific matrix to all patches. No cluster installation tests were performed.

## argocd.yaml

**Latest release:** v3.6.3

**Disposition:** Added Argo CD 3.6 => Kubernetes >=1.34, <1.38 from the v3.6.3 tested matrix; updated research comment.

**Evidence:**
- [https://api.github.com/repos/argoproj/argo-cd/releases/latest](https://api.github.com/repos/argoproj/argo-cd/releases/latest): "tag_name": "v3.6.3"
- [https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.3/docs/operator-manual/tested-kubernetes-versions.md](https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.3/docs/operator-manual/tested-kubernetes-versions.md): | 3.6 | v1.37, v1.36, v1.35, v1.34 |

**Limitations:** Matrix represents tested minors, not proof of incompatibility outside the listed range; the matcher returns NotCompatible outside a positive range. The graph groups patches within each application minor; evidence is for v3.6.3, not necessarily earlier patches.

## argoworkflows.yaml

**Latest release:** v4.1.7

**Disposition:** Updated latest-release research comment; existing 4.1 range remains >=1.34, <1.37.

**Evidence:**
- [https://api.github.com/repos/argoproj/argo-workflows/releases/latest](https://api.github.com/repos/argoproj/argo-workflows/releases/latest): "tag_name": "v4.1.7"
- [https://raw.githubusercontent.com/argoproj/argo-workflows/v4.1.7/docs/tested-kubernetes-versions.md](https://raw.githubusercontent.com/argoproj/argo-workflows/v4.1.7/docs/tested-kubernetes-versions.md): This version is tested under Kubernetes v1.34.9 and v1.36.2.

**Limitations:** Kubernetes 1.35 is included under the repository's explicit maintainer-requested continuous-envelope interpretation; it is not listed as directly tested. The graph groups all source patches by minor.

## aws-lb-controller.yaml

**Latest release:** v3.7.1

**Disposition:** Updated release reference to v3.7.1; did not add a 3.7 edge because a minimum requirement alone is not a release-specific compatibility guarantee.

**Evidence:**
- [https://api.github.com/repos/kubernetes-sigs/aws-load-balancer-controller/releases/latest](https://api.github.com/repos/kubernetes-sigs/aws-load-balancer-controller/releases/latest): "tag_name": "v3.7.1"
- [https://raw.githubusercontent.com/kubernetes-sigs/aws-load-balancer-controller/v3.7.1/docs/deploy/installation.md](https://raw.githubusercontent.com/kubernetes-sigs/aws-load-balancer-controller/v3.7.1/docs/deploy/installation.md): * AWS Load Balancer Controller v2.5.0+ requires Kubernetes 1.22+

**Limitations:** Upstream states a 1.22+ minimum under Supported Kubernetes versions; it does not establish a tested ceiling or guarantee compatibility for every future Kubernetes version. Existing older open-ended edges may overstate support and are unchanged. No 3.7 edge means Unknown, not proven incompatible.

## cert-manager.yaml

**Latest release:** v1.21.3

**Disposition:** Updated release/version research comments; existing 1.21 range remains >=1.33, <1.37.

**Evidence:**
- [https://api.github.com/repos/cert-manager/cert-manager/releases/latest](https://api.github.com/repos/cert-manager/cert-manager/releases/latest): "tag_name": "v1.21.3"
- [https://cert-manager.io/docs/releases/](https://cert-manager.io/docs/releases/): | [1.21](https://cert-manager.io/docs/releases/release-notes/release-notes-1.21/) | Jul 08, 2026 | Release of 1.23 | 1.33 → 1.36 / 4.20 → 4.22 | 1.33 → 1.36 |

**Limitations:** The matrix is minor-level, not a guarantee for each individual patch; out-of-range does not prove breakage.

## cilium.yaml

**Latest release:** v1.20.5

**Disposition:** Updated release/version research comments; existing 1.20 range remains >=1.33, <1.37.

**Evidence:**
- [https://api.github.com/repos/cilium/cilium/releases/latest](https://api.github.com/repos/cilium/cilium/releases/latest): "tag_name": "v1.20.5"
- [https://raw.githubusercontent.com/cilium/cilium/v1.20.5/Documentation/network/kubernetes/compatibility.rst](https://raw.githubusercontent.com/cilium/cilium/v1.20.5/Documentation/network/kubernetes/compatibility.rst): All Kubernetes versions listed are e2e tested and guaranteed to be compatible
- [https://raw.githubusercontent.com/cilium/cilium/v1.20.5/Documentation/network/kubernetes/compatibility.rst](https://raw.githubusercontent.com/cilium/cilium/v1.20.5/Documentation/network/kubernetes/compatibility.rst): | 1.33, 1.34, 1.35, 1.36 | * `networking.k8s.io/v1`_ | :term:`CustomResourceDefinition` |

**Limitations:** Release-tagged raw documentation is used; patch-level application behavior is represented by a minor-level edge. Unlisted Kubernetes versions are not proved incompatible.

## datadog.yaml

**Latest release:** 7.86.0 (Agent; Cluster Agent image 7.86.0 also exists)

**Disposition:** No YAML changes: declined to add Agent and Cluster Agent 7.85/7.86 compatibility edges because the cited table provides feature minima rather than release-specific tested compatibility.

**Evidence:**
- [https://api.github.com/repos/DataDog/datadog-agent/releases/latest](https://api.github.com/repos/DataDog/datadog-agent/releases/latest): "tag_name": "7.86.0"
- [https://api.github.com/repos/DataDog/datadog-agent/releases/tags/7.85.0](https://api.github.com/repos/DataDog/datadog-agent/releases/tags/7.85.0): "tag_name": "7.85.0"
- [https://hub.docker.com/v2/repositories/datadog/cluster-agent/tags/7.86.0](https://hub.docker.com/v2/repositories/datadog/cluster-agent/tags/7.86.0): "name":"7.86.0"
- [https://hub.docker.com/v2/repositories/datadog/cluster-agent/tags/7.85.0](https://hub.docker.com/v2/repositories/datadog/cluster-agent/tags/7.85.0): "name":"7.85.0"
- [https://docs.datadoghq.com/containers/kubernetes/installation.md](https://docs.datadoghq.com/containers/kubernetes/installation.md): Some features related to later Kubernetes versions require a minimum Datadog Agent version.
- [https://docs.datadoghq.com/containers/kubernetes/installation.md](https://docs.datadoghq.com/containers/kubernetes/installation.md): | 1.33.0+            | 7.67.0+       | 7.67.0+               | Fixes incompatibilities with Kubernetes `AllocatedResources` in `/pods` output |

**Limitations:** An Agent feature minimum is not a tested Kubernetes compatibility range; absence of 7.85 and 7.86 edges means Unknown, not proof of incompatibility. Existing older edges also invert feature minima into broad positive ranges, which may overstate support; left unchanged because no authoritative replacement matrix was located. An image tag alone proves publication, not Kubernetes compatibility or that it is the latest Cluster Agent tag.

## external-dns.yaml

**Latest release:** v0.24.0

**Disposition:** Added 0.24 -> Kubernetes >=1.21, previously no matching edge; updated release source comment.

**Evidence:**
- [https://github.com/kubernetes-sigs/external-dns/releases/tag/v0.24.0](https://github.com/kubernetes-sigs/external-dns/releases/tag/v0.24.0): v0.24.0
- [https://github.com/kubernetes-sigs/external-dns/blob/v0.24.0/README.md#kubernetes-version-compatibility](https://github.com/kubernetes-sigs/external-dns/blob/v0.24.0/README.md#kubernetes-version-compatibility): | ExternalDNS | ≤ 0.9.x | ≥ 0.10.x and ≤ 0.17.x | ≥ 0.18.x | / | Kubernetes 1.21 | ✅ | ✅ | ✅ | / | Kubernetes ≥ 1.22 and ≤ 1.32 | ❌ | ✅ | ✅ | / | Kubernetes ≥ 1.33 | ❌ | ❌ | ✅ |

**Limitations:** Open-ended matrix includes 1.35 and 1.36 by policy, not individual test results. Chart releases are a separate version stream. The checker returns NotCompatible outside a positive edge; older explicit negative duplicate edges are unreachable because it returns at the first matching source/destination minor.

## external-secrets.yaml

**Latest release:** v2.15.0

**Disposition:** Added 2.14 and 2.15 -> Kubernetes >=1.37, <1.38, previously no matching edges; updated release source comments.

**Evidence:**
- [https://github.com/external-secrets/external-secrets/releases/tag/v2.15.0](https://github.com/external-secrets/external-secrets/releases/tag/v2.15.0): v2.15.0
- [https://external-secrets.io/v2.15.0/introduction/stability-support/](https://external-secrets.io/v2.15.0/introduction/stability-support/): | ESO Version | Kubernetes Version | Release Date | End of Life | / | 2.15 | 1.37 | Nov 10, 2026 | Next release | / | 2.14 | 1.37 | Oct 16, 2026 | Nov 10, 2026 |
- [https://external-secrets.io/v2.15.0/introduction/stability-support/](https://external-secrets.io/v2.15.0/introduction/stability-support/): We do not do test coverage for any other kubernetes version than the ones running on our test suites.
- [https://github.com/external-secrets/external-secrets/releases/tag/v2.14.0](https://github.com/external-secrets/external-secrets/releases/tag/v2.14.0): 23 Oct 15:06

**Limitations:** 1.35 and 1.36 are not listed for 2.14/2.15; untested does not prove incompatible, but the existing matcher reports out-of-range as NotCompatible. Upstream matrix dates v2.14 Oct 16 but its GitHub release was published Oct 23. Minor-level edges cannot express patch-specific variations.

## falco.yaml

**Latest release:** 0.45.2

**Disposition:** Updated release comment from 0.45.1 to 0.45.2; left Kubernetes edges empty.

**Evidence:**
- [https://github.com/falcosecurity/falco/releases/tag/0.45.2](https://github.com/falcosecurity/falco/releases/tag/0.45.2): # 0.45.2
- [https://falco.org/docs/setup/operator/#prerequisites](https://falco.org/docs/setup/operator/#prerequisites): Kubernetes

**Limitations:** No release-specific Kubernetes compatibility matrix found for the Falco runtime image, including Kubernetes 1.35/1.36. Falco Operator prerequisites are not runtime evidence; no unsupported claim added.

## flux.yaml

**Latest release:** v2.10.1

**Disposition:** Added distribution 2.10 -> Kubernetes >=1.35.2, <1.36 || >=1.36.1, <1.38, previously no matching edge; updated release and coverage comments.

**Evidence:**
- [https://github.com/fluxcd/flux2/releases/tag/v2.10.1](https://github.com/fluxcd/flux2/releases/tag/v2.10.1): # v2.10.1
- [https://github.com/fluxcd/flux2/releases/tag/v2.10.0](https://github.com/fluxcd/flux2/releases/tag/v2.10.0): This release is compatible with the following Kubernetes versions: /  / | Kubernetes version | Minimum required | / | --- | --- | / | `v1.35` | `>= 1.35.2` | / | `v1.36` | `>= 1.36.1` | / | `v1.37` | `>= 1.37.0` |

**Limitations:** Compatibility matrix is specifically for 2.10.0; the source-minor model also applies it to 2.10.1, whose patch notes do not repeat the matrix. Distribution version is not a controller image version and node has no automatic discovery. The matcher reports undocumented versions as NotCompatible.

## gatekeeper.yaml

**Latest release:** v3.23.1

**Disposition:** No range change. Clarified that 1.34-1.37 policy assumptions were as of 2026-10-20 and Kubernetes 1.34 has since reached EOL.

**Evidence:**
- [https://github.com/open-policy-agent/gatekeeper/releases/tag/v3.23.1](https://github.com/open-policy-agent/gatekeeper/releases/tag/v3.23.1): # v3.23.1
- [https://github.com/open-policy-agent/gatekeeper/blob/v3.23.1/docs/Release_Management.md#supported-kubernetes-versions](https://github.com/open-policy-agent/gatekeeper/blob/v3.23.1/docs/Release_Management.md#supported-kubernetes-versions): Gatekeeper is assumed to be compatible with the current Kubernetes Supported Versions
- [https://kubernetes.io/releases/patch-releases/](https://kubernetes.io/releases/patch-releases/): | 1.34 | 1.34.13 | 2026-10-27 |

**Limitations:** Current support policy is an assumption and not test evidence; previously recorded historical support ranges were retained. Kubernetes 1.35/1.36 fall under the current active-branch assumption, not the pinned CI matrix. The rendered Kubernetes branch value is a link in source.

## istio.yaml

**Latest release:** 1.32.0

**Disposition:** Added Istio 1.32 -> Kubernetes >=1.33, <1.38, previously no matching edge; updated comments.

**Evidence:**
- [https://github.com/istio/istio/releases/tag/1.32.0](https://github.com/istio/istio/releases/tag/1.32.0): # Istio 1.32.0
- [https://istio.io/latest/docs/releases/supported-releases/](https://istio.io/latest/docs/releases/supported-releases/): | Version | Currently Supported | Release Date | End of Life | Supported Kubernetes Versions | Tested, but not supported | Gateway API Version | / | 1.32 | Yes | Nov 9, 2026 | ~Jun 2027 (Expected) | 1.33, 1.34, 1.35, 1.36, 1.37 |  | v1.6.1 |

**Limitations:** Support table includes Kubernetes 1.35 and 1.36. The minor-level model cannot express differences between individual Istio patches. Tested-but-unsupported versions are not included; the matcher reports out-of-range as NotCompatible.

## jaeger.yaml

**Latest release:** 2.23.0

**Disposition:** Updated release inventory comments; retained empty compatibility edges.

**Evidence:**
- [https://github.com/jaegertracing/jaeger/releases/tag/v2.23.0](https://github.com/jaegertracing/jaeger/releases/tag/v2.23.0): Release v2.23.0
- [https://www.jaegertracing.io/docs/2.23/deployment/kubernetes/](https://www.jaegertracing.io/docs/2.23/deployment/kubernetes/): The OpenTelemetry Operator can be used to manage Jaeger v2.

**Limitations:** No Jaeger runtime-specific Kubernetes support matrix found for 1.35, 1.36 or 1.37; operator or chart requirements are not runtime support evidence.

## keda.yaml

**Latest release:** 2.21.1

**Disposition:** Updated latest-release comment; retained existing 2.21 Kubernetes range >=1.34, <1.37.

**Evidence:**
- [https://github.com/kedacore/keda/releases/tag/v2.21.1](https://github.com/kedacore/keda/releases/tag/v2.21.1): We are happy to release KEDA 2.21.1
- [https://keda.sh/docs/2.21/operate/cluster/#kubernetes-compatibility](https://keda.sh/docs/2.21/operate/cluster/#kubernetes-compatibility): | v2.21 | v1.34 - v1.36 |

**Limitations:** Matrix is the tested window for the 2.21 line, not a guarantee about every patch; Kubernetes 1.35 and 1.36 tested, 1.37 not listed; unlisted does not establish breakage.

## kubernetes.yaml

**Latest release:** 1.37.3

**Disposition:** Updated release comment; retained discovery-only node.

**Evidence:**
- [https://kubernetes.io/releases/](https://kubernetes.io/releases/): **Latest Release:** 1.37.3 (released: 2026-11-25)

**Limitations:** A Kubernetes identity node does not itself assert compatibility with Kubernetes 1.35, 1.36 or 1.37; tool-specific edges belong in each tool file.

## kyverno.yaml

**Latest release:** 1.20.0

**Disposition:** Added 1.20 -> Kubernetes >=1.34, <1.38; retained historical rows.

**Evidence:**
- [https://github.com/kyverno/kyverno/releases/tag/v1.20.0](https://github.com/kyverno/kyverno/releases/tag/v1.20.0): v1.20.0
- [https://kyverno.io/docs/installation/releases/](https://kyverno.io/docs/installation/releases/): | **Supported Release:** | v1.20 (released: Nov 2026) |
- [https://kyverno.io/docs/installation/releases/](https://kyverno.io/docs/installation/releases/): | **Kubernetes Versions Supported:** | v1.34 - v1.37 |
- [https://kyverno.io/docs/installation/releases/](https://kyverno.io/docs/installation/releases/): Other Kubernetes versions may work, but are not tested and therefore no guarantees are made as to their full compatibility.

**Limitations:** 1.35, 1.36 and 1.37 are listed for 1.20; absence from other releases' documented ranges is not proof of breakage. Source minor matching cannot distinguish patch-level changes.

## linkerd.yaml

**Latest release:** 2.20 (latest numbered release documented; public GitHub releases are edge stream)

**Disposition:** None: existing 2.20 range >=1.31, <1.36 matches official table.

**Evidence:**
- [https://linkerd.io/2026/06/23/announcing-linkerd-2.20/](https://linkerd.io/2026/06/23/announcing-linkerd-2.20/): Linkerd 2.20 is now available!
- [https://linkerd.io/2-edge/reference/k8s-versions/](https://linkerd.io/2-edge/reference/k8s-versions/): | `2.20` | `1.31` | `1.35` |
- [https://github.com/linkerd/linkerd2/releases](https://github.com/linkerd/linkerd2/releases): edge-26.11.3

**Limitations:** The upstream table lists 1.35 but not 1.36 or 1.37 for 2.20. Numbered releases and public edge releases have different identities; no edge version translated to a numbered minor. Exact latest numbered patch not verified.

## nginx-ingress.yaml

**Latest release:** 5.8.1

**Disposition:** Added F5 NGINX Ingress Controller 5.8 -> Kubernetes >=1.30, <1.38.

**Evidence:**
- [https://docs.nginx.com/nginx-ingress-controller/changelog/#581](https://docs.nginx.com/nginx-ingress-controller/changelog/#581): This release was fully tested on the following Kubernetes versions: 1.30-1.37.
- [https://docs.nginx.com/nginx-ingress-controller/changelog/](https://docs.nginx.com/nginx-ingress-controller/changelog/): | 5.8.1 | 1.30 - 1.37 | 2.9.1 | 3.9.1 | 1.31.10 / R37.3.1.1 |
- [https://docs.nginx.com/nginx-ingress-controller/changelog/#581](https://docs.nginx.com/nginx-ingress-controller/changelog/#581): For NGINX, use the 5.8.1 images from DockerHub

**Limitations:** The matrix describes 5.8.1 tested on 1.35, 1.36 and 1.37; the minor-level edge cannot distinguish 5.8.0 from 5.8.1. This is F5 NIC, not community ingress-nginx.

## opentelemetry-collector.yaml

**Latest release:** {"collector_contrib": "v0.166.0", "operator": "v0.164.0"}

**Disposition:** Add operator 0.162, 0.163 and 0.164 Kubernetes >=1.25.0, <1.38.0 and cert-manager >=1.0.0, <2.0.0; update research comments. No Collector runtime edges added.

**Evidence:**
- [https://github.com/open-telemetry/opentelemetry-collector-releases/releases/tag/v0.166.0](https://github.com/open-telemetry/opentelemetry-collector-releases/releases/tag/v0.166.0): v0.166.0
- [https://github.com/open-telemetry/opentelemetry-operator/releases/tag/v0.164.0](https://github.com/open-telemetry/opentelemetry-operator/releases/tag/v0.164.0): Release v0.164.0
- [https://raw.githubusercontent.com/open-telemetry/opentelemetry-operator/v0.164.0/docs/getting-started/compatibility.md](https://raw.githubusercontent.com/open-telemetry/opentelemetry-operator/v0.164.0/docs/getting-started/compatibility.md): | v0.164.0               | v1.25 to v1.37 | v1           | v0.94.2               | / | v0.163.0               | v1.25 to v1.37 | v1           | v0.94.2               | / | v0.162.0               | v1.25 to v1.37 | v1           | v0.94.1               |
- [https://raw.githubusercontent.com/open-telemetry/opentelemetry-operator/v0.164.0/docs/getting-started/compatibility.md](https://raw.githubusercontent.com/open-telemetry/opentelemetry-operator/v0.164.0/docs/getting-started/compatibility.md): The Target Allocator supports prometheus-operator CRDs like ServiceMonitor, and it does so by using packages imported from prometheus-operator itself. The table shows which version is shipped with a given operator version.

**Limitations:** Collector runtime and Operator are different discovered products; operator matrix cannot substantiate runtime compatibility. Matrix cert-manager v1 is interpreted as major version 1; source-minor matching cannot express patch-specific variation. Kubernetes 1.35 and 1.36 are included in the new operator rows; versions outside a positive edge are reported NotCompatible by the application, not proven broken.

## prometheus.yaml

**Latest release:** v0.95.2 (Prometheus Operator, not Prometheus server)

**Disposition:** Updated release comments only. Omitted 0.95 edge: minimum plus a configured CI target does not establish a continuous support range.

**Evidence:**
- [https://github.com/prometheus-operator/prometheus-operator/releases/tag/v0.95.2](https://github.com/prometheus-operator/prometheus-operator/releases/tag/v0.95.2): 0.95.2 / 2026-11-10
- [https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/v0.95.2/Documentation/getting-started/compatibility.md](https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/v0.95.2/Documentation/getting-started/compatibility.md): Due to the use of [Common Expression Language](https://kubernetes.io/docs/reference/using-api/cel/) (CEL) in Custom Resource Definitions, prometheus-operator >= v0.84.0 requires Kubernetes >= v1.25.0 (or v1.23.0 with the `CustomResourceValidationExpressions` feature gate enabled).
- [https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/v0.95.2/.github/env](https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/v0.95.2/.github/env): kind-image=kindest/node:v1.37.0
- [https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/v0.95.2/Documentation/getting-started/compatibility.md](https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/v0.95.2/Documentation/getting-started/compatibility.md): It is recommended to use versions of the components identical or close to the versions used by the operator's end-to-end test suite (the specific version numbers are listed below).

**Limitations:** CI configuration is not evidence every intermediate minor was tested; minimum and CI horizon are different evidence types, in line with the existing file convention. Kubernetes 1.35/1.36 meet the minimum but are not individually proven tested by the CI environment. Conditional 1.23 is not encoded. The first excluded minor is not proven incompatible. Existing historical edges using the minimum-plus-CI-horizon convention were not revalidated and may overstate support.

## stakater-reloader.yaml

**Latest release:** v1.4.25

**Disposition:** Update release, date and tagged policy comments; existing 1.4 edge already covers the latest stable application minor.

**Evidence:**
- [https://github.com/stakater/Reloader/releases/tag/v1.4.25](https://github.com/stakater/Reloader/releases/tag/v1.4.25): v1.4.25
- [https://raw.githubusercontent.com/stakater/Reloader/v1.4.25/README.md](https://raw.githubusercontent.com/stakater/Reloader/v1.4.25/README.md): Reloader is compatible with Kubernetes >= 1.19
- [https://github.com/stakater/Reloader/releases/tag/v2.0.0-beta.3](https://github.com/stakater/Reloader/releases/tag/v2.0.0-beta.3): v2.0.0-beta.3

**Limitations:** 1.35 and 1.36 are covered by the open-ended upstream policy, not separately established as tested. Chart releases and v2 prereleases are not stable application releases.

## vault-secrets-operator.yaml

**Latest release:** v1.6.2

**Disposition:** Update latest release and tagged CI links; retain the existing 1.6 Kubernetes >=1.33, <1.37 edge.

**Evidence:**
- [https://github.com/hashicorp/vault-secrets-operator/releases/tag/v1.6.2](https://github.com/hashicorp/vault-secrets-operator/releases/tag/v1.6.2): v1.6.2
- [https://raw.githubusercontent.com/hashicorp/vault-secrets-operator/v1.6.2/.github/workflows/build.yaml](https://raw.githubusercontent.com/hashicorp/vault-secrets-operator/v1.6.2/.github/workflows/build.yaml): K8S_VERSIONS: '["1.37.0", "1.36.4", "1.35.8", "1.34.11", "1.33.12"]'

**Limitations:** Tagged workflow configures tests; it does not itself prove results or support for every patch. Latest 1.6 CI includes 1.35/1.36 and configures 1.37, but the existing edge conservatively retains the previously documented intersection through 1.36. A CI-only version is not claimed unsupported. Minor-level edge projects the latest patch's evidence across the 1.6 line.

## velero.yaml

**Latest release:** v1.19.0

**Disposition:** Add 1.19 Kubernetes >=1.18.0, <1.38.0, representing upstream's expected compatibility through Kubernetes 1.37, the latest released minor at review. The tested versions are 1.36.5 and 1.37.1.

**Evidence:**
- [https://github.com/velero-io/velero/releases/tag/v1.19.0](https://github.com/velero-io/velero/releases/tag/v1.19.0): v1.19.0
- [https://raw.githubusercontent.com/velero-io/velero/v1.19.0/README.md](https://raw.githubusercontent.com/velero-io/velero/v1.19.0/README.md): | Velero version | Expected Kubernetes version compatibility | Tested on Kubernetes version        | / |----------------|-------------------------------------------|-------------------------------------| / | 1.19           | 1.18-latest                               | 1.36.5 and 1.37.1                   |
- [https://raw.githubusercontent.com/velero-io/velero/v1.19.0/README.md](https://raw.githubusercontent.com/velero-io/velero/v1.19.0/README.md): The table above is meant to track the current testing coverage and the expected supported Kubernetes versions for each Velero version.

**Limitations:** Kubernetes 1.18–1.37 is expected compatible, not individually tested; the matrix lists only 1.36.5 and 1.37.1 as tested. The upper bound snapshots "latest" at the review date and requires future maintenance. Versions outside the edge are not proven incompatible; the matcher nevertheless reports NotCompatible.
