import models.io.upbound.awsm.rds.v1beta1 as rdsv1beta1
import models.io.upbound.dev.meta.v1alpha1 as metav1alpha1
import models.io.upbound.platform.aws.v1alpha1 as platformawsv1alpha1

_networkIdLabel = "networks.aws.platform.upbound.io/network-id"

# One of the two composed resources as a plain dict instead of a typed model: a model rejects
# expression keys such as "(field == null)" and fills in its own defaults, which would hide
# what an expectation leaves out.
_composed = lambda kind: str, resourceName: str, xr: any, spec: any -> any {
    {
        apiVersion = "rds.aws.m.upbound.io/v1beta1"
        kind = kind
        metadata = {
            annotations = {
                "crossplane.io/composition-resource-name" = resourceName
            }
            generateName = "{}-".format(xr.name)
            # Crossplane sets this one, whatever namespace the function returns.
            namespace = xr.namespace
            # The external name is the provider's to set.
            "(annotations.\"crossplane.io/external-name\" == null)" = True
        }
        spec = spec
    }
}

_instance = lambda xr: any, spec: any -> any {
    _composed("Instance", "RDSInstanceSmall", xr, spec)
}

_subnetGroup = lambda xr: any, spec: any -> any {
    _composed("SubnetGroup", "compositeSQLInstanceDbSubnetGroup", xr, spec)
}

# The instance and the subnet group are all an SQLInstance composes. The references are counted
# and not listed, because Crossplane generates the names in them.
_noOtherResource = lambda xr: any -> any {
    {
        apiVersion = "aws.platform.upbound.io/v1alpha1"
        kind = "SQLInstance"
        metadata = xr
        spec.crossplane = {
            "(length(resourceRefs))" = 2
        }
    }
}

_mariadb = {
    name = "configuration-aws-database-mariadb"
    namespace = "default"
}

_postgres = {
    name = "configuration-aws-database-postgres"
    namespace = "default"
}

# Another name and namespace than the examples have.
_orders = {
    name = "orders"
    namespace = "team-a"
}

_items = [
    metav1alpha1.CompositionTest{
        metadata.name: "TestMariaDB"
        spec = {
            assertResources: [
                platformawsv1alpha1.SQLInstance{
                    metadata = {
                        name = "configuration-aws-database-mariadb"
                        namespace = "default"
                    }
                    spec = {
                        parameters = {
                            autoGeneratePassword = True
                            engine = "mariadb"
                            engineVersion = "11.8.3"
                            networkRef = {
                                id = "configuration-aws-database"
                            }
                            passwordSecretRef = {
                                key = "password"
                                name = "mariadbsecret"
                            }
                            region = "us-west-2"
                            storageGB = 5
                        }
                    }
                }
                rdsv1beta1.Instance{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "RDSInstanceSmall"
                        }
                        generateName = "configuration-aws-database-mariadb-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-database-mariadb"
                        }
                    }
                    spec = {
                        forProvider = {
                            allocatedStorage = 5
                            autoGeneratePassword = True
                            dbName = "upbound"
                            dbSubnetGroupNameSelector = {
                                matchControllerRef = True
                            }
                            engine = "mariadb"
                            engineVersion = "11.8.3"
                            instanceClass = "db.t3.micro"
                            passwordSecretRef = {
                                key = "password"
                                name = "mariadbsecret"
                            }
                            publiclyAccessible = False
                            region = "us-west-2"
                            skipFinalSnapshot = True
                            username = "masteruser"
                            vpcSecurityGroupIdSelector = {
                                matchLabels = {
                                    "networks.aws.platform.upbound.io/network-id" = "configuration-aws-database"
                                }
                            }
                        }
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                        writeConnectionSecretToRef = {
                            name = "configuration-aws-database-mariadb-sql"
                        }
                    }
                }
                rdsv1beta1.SubnetGroup{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "compositeSQLInstanceDbSubnetGroup"
                        }
                        generateName = "configuration-aws-database-mariadb-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-database-mariadb"
                        }
                    }
                    spec = {
                        forProvider = {
                            description = "An excellent formation of subnetworks."
                            region = "us-west-2"
                            subnetIdSelector = {
                                matchLabels = {
                                    "networks.aws.platform.upbound.io/network-id" = "configuration-aws-database"
                                }
                            }
                        }
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                _noOtherResource(_mariadb)
                _instance(_mariadb, {})
                _subnetGroup(_mariadb, {})
            ]
            compositionPath: "apis/sqlinstances/composition.yaml"
            xrdPath: "apis/sqlinstances/definition.yaml"
            xrPath: "examples/sqlinstance/mariadb-xr.yaml"
            timeoutSeconds: 60
            validate: False
        }
    }
    metav1alpha1.CompositionTest{
        metadata.name: "TestPostgres"
        spec = {
            assertResources: [
                platformawsv1alpha1.SQLInstance{
                    metadata = {
                        name = "configuration-aws-database-postgres"
                        namespace = "default"
                    }
                    spec = {
                        parameters = {
                            engine = "postgres"
                            engineVersion = "18"
                            networkRef = {
                                id = "configuration-aws-database"
                            }
                            passwordSecretRef = {
                                key = "password"
                                name = "psqlsecret"
                            }
                            region = "us-west-2"
                            storageGB = 5
                        }
                    }
                }
                rdsv1beta1.Instance{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "RDSInstanceSmall"
                        }
                        generateName = "configuration-aws-database-postgres-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-database-postgres"
                        }
                    }
                    spec = {
                        forProvider = {
                            allocatedStorage = 5
                            dbName = "upbound"
                            dbSubnetGroupNameSelector = {
                                matchControllerRef = True
                            }
                            engine = "postgres"
                            engineVersion = "18"
                            instanceClass = "db.t3.micro"
                            passwordSecretRef = {
                                key = "password"
                                name = "psqlsecret"
                            }
                            publiclyAccessible = False
                            region = "us-west-2"
                            skipFinalSnapshot = True
                            username = "masteruser"
                            vpcSecurityGroupIdSelector = {
                                matchLabels = {
                                    "networks.aws.platform.upbound.io/network-id" = "configuration-aws-database"
                                }
                            }
                        }
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                        writeConnectionSecretToRef = {
                            name = "configuration-aws-database-postgres-sql"
                        }
                    }
                }
                rdsv1beta1.SubnetGroup{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "compositeSQLInstanceDbSubnetGroup"
                        }
                        generateName = "configuration-aws-database-postgres-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-database-postgres"
                        }
                    }
                    spec = {
                        forProvider = {
                            description = "An excellent formation of subnetworks."
                            region = "us-west-2"
                            subnetIdSelector = {
                                matchLabels = {
                                    "networks.aws.platform.upbound.io/network-id" = "configuration-aws-database"
                                }
                            }
                        }
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                _noOtherResource(_postgres)
                _instance(_postgres, {
                    forProvider = {
                        # Left out of the XR, so left out here: not False.
                        "(autoGeneratePassword == null)" = True
                    }
                })
                _subnetGroup(_postgres, {})
            ]
            compositionPath: "apis/sqlinstances/composition.yaml"
            xrdPath: "apis/sqlinstances/definition.yaml"
            xrPath: "examples/sqlinstance/postgres-xr.yaml"
            timeoutSeconds: 60
            validate: False
        }
    }
    # Every parameter at a value that is neither its default nor an example's, except engine:
    # the examples have both of its values.
    metav1alpha1.CompositionTest{
        metadata.name: "TestAllParameters"
        spec = {
            assertResources: [
                _noOtherResource(_orders)
                _instance(_orders, {
                    forProvider = {
                        allocatedStorage = 42
                        autoGeneratePassword = False
                        engine = "mariadb"
                        engineVersion = "10.11.14"
                        passwordSecretRef = {
                            key = "master"
                            name = "orders-credentials"
                        }
                        region = "eu-central-1"
                        vpcSecurityGroupIdSelector.matchLabels = {
                            "${_networkIdLabel}" = "shared-network"
                        }
                    }
                    managementPolicies = ["Observe"]
                    providerConfigRef = {
                        kind = "ProviderConfig"
                        name = "other"
                    }
                    writeConnectionSecretToRef.name = "orders-sql"
                })
                _subnetGroup(_orders, {
                    forProvider = {
                        region = "eu-central-1"
                        subnetIdSelector.matchLabels = {
                            "${_networkIdLabel}" = "shared-network"
                        }
                    }
                    managementPolicies = ["Observe"]
                    providerConfigRef = {
                        kind = "ProviderConfig"
                        name = "other"
                    }
                })
            ]
            compositionPath: "apis/sqlinstances/composition.yaml"
            xrdPath: "apis/sqlinstances/definition.yaml"
            xr: {
                apiVersion = "aws.platform.upbound.io/v1alpha1"
                kind = "SQLInstance"
                metadata = _orders
                spec.parameters = {
                    autoGeneratePassword = False
                    engine = "mariadb"
                    engineVersion = "10.11.14"
                    managementPolicies = ["Observe"]
                    networkRef.id = "shared-network"
                    passwordSecretRef = {
                        key = "master"
                        name = "orders-credentials"
                    }
                    providerConfigName = "other"
                    region = "eu-central-1"
                    storageGB = 42
                }
            }
            timeoutSeconds: 60
            validate: False
        }
    }
    # Empty values the API accepts: an empty managementPolicies means the default, an empty
    # providerConfigName means no reference at all, and the others are passed on as they are.
    metav1alpha1.CompositionTest{
        metadata.name: "TestEmptyValues"
        spec = {
            assertResources: [
                _noOtherResource(_orders)
                _instance(_orders, {
                    forProvider = {
                        allocatedStorage = 0
                        engineVersion = ""
                        vpcSecurityGroupIdSelector.matchLabels = {
                            "${_networkIdLabel}" = ""
                        }
                    }
                    managementPolicies = ["*"]
                    "(providerConfigRef == null)" = True
                })
                _subnetGroup(_orders, {
                    forProvider.subnetIdSelector.matchLabels = {
                        "${_networkIdLabel}" = ""
                    }
                    managementPolicies = ["*"]
                    "(providerConfigRef == null)" = True
                })
            ]
            compositionPath: "apis/sqlinstances/composition.yaml"
            xrdPath: "apis/sqlinstances/definition.yaml"
            xr: {
                apiVersion = "aws.platform.upbound.io/v1alpha1"
                kind = "SQLInstance"
                metadata = _orders
                spec.parameters = {
                    engine = "postgres"
                    engineVersion = ""
                    managementPolicies = []
                    networkRef.id = ""
                    passwordSecretRef = {
                        key = "password"
                        name = "psqlsecret"
                    }
                    providerConfigName = ""
                    region = "us-west-2"
                    storageGB = 0
                }
            }
            timeoutSeconds: 60
            validate: False
        }
    }
]
items= _items
