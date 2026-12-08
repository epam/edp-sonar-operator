package qualityprofile

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/epam/edp-sonar-operator/api/common"
	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
	sonarclient "github.com/epam/edp-sonar-operator/pkg/client/sonar"
)

var _ = Describe("SonarQualityProfile controller", func() {
	sonarQualityProfileCRName := "sonar-profile"
	It("Should create SonarQualityProfile object", func() {
		By("By creating a new SonarQualityProfile object")
		newSonarQualityProfile := &sonarApi.SonarQualityProfile{
			ObjectMeta: metav1.ObjectMeta{
				Name:      sonarQualityProfileCRName,
				Namespace: namespace,
			},
			Spec: sonarApi.SonarQualityProfileSpec{
				Name:     "test-profile",
				Default:  true,
				Language: "go",
				Rules: map[string]sonarApi.Rule{
					"go:S126": {
						Severity: "CRITICAL",
					},
					"go:S1151": {
						Severity: "MAJOR",
						Params:   `max="6"`,
					},
				},
				SonarRef: common.SonarRef{
					Name: sonarName,
				},
			},
		}
		Expect(k8sClient.Create(ctx, newSonarQualityProfile)).Should(Succeed())
		Eventually(func() bool {
			createdSonarQualityprofile := &sonarApi.SonarQualityProfile{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: sonarQualityProfileCRName, Namespace: namespace}, createdSonarQualityprofile)
			if err != nil {
				return false
			}

			return createdSonarQualityprofile.Status.Value == common.StatusCreated && createdSonarQualityprofile.Status.Error == ""
		}, timeout, interval).Should(BeTrue())
	})
	It("Should update SonarQualityProfile object", func() {
		By("Getting SonarQualityProfile object")
		createdSonarQualityProfile := &sonarApi.SonarQualityProfile{}
		err := k8sClient.Get(ctx, types.NamespacedName{Name: sonarQualityProfileCRName, Namespace: namespace}, createdSonarQualityProfile)
		Expect(err).Should(Succeed())

		By("Updating SonarQualityProfile object")
		delete(createdSonarQualityProfile.Spec.Rules, "go:S1151")

		Expect(k8sClient.Update(ctx, createdSonarQualityProfile)).Should(Succeed())
	})
	It("Should delete SonarQualityProfile object", func() {
		By("Creating not default SonarQualityProfile object")
		profile := &sonarApi.SonarQualityProfile{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "not-default-profile",
				Namespace: namespace,
			},
			Spec: sonarApi.SonarQualityProfileSpec{
				Name:    "not-default-profile",
				Default: false,
			},
		}
		Expect(k8sClient.Create(ctx, profile)).Should(Succeed())

		By("Getting SonarQualityProfile object")
		profileToDelete := &sonarApi.SonarQualityProfile{}
		err := k8sClient.Get(ctx, types.NamespacedName{Name: profile.Name, Namespace: profile.Namespace}, profileToDelete)
		Expect(err).Should(Succeed())

		By("Deleting SonarQualityProfile object")
		Expect(k8sClient.Delete(ctx, profileToDelete)).Should(Succeed())
		Eventually(func() bool {
			deletedProfile := &sonarApi.SonarQualityProfile{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: profile.Name, Namespace: profile.Namespace}, deletedProfile)
			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue())
	})
	It("Should sync parent, own, overridden and inherited rules", func() {
		const (
			crName      = "child-profile"
			profileName = "child-profile"
			parentName  = "Sonar way"
			ownRule     = "java:S104"
		)

		sc := sonarclient.NewClient(sonarUrl, sonarUser, sonarPassword)
		namespacedName := types.NamespacedName{Name: crName, Namespace: namespace}

		activeRules := func() map[string]sonarclient.ActiveRule {
			profile, err := sc.GetQualityProfile(ctx, profileName, "java")
			Expect(err).ShouldNot(HaveOccurred())

			rules, err := sc.GetQualityProfileActiveRules(ctx, profile.Key)
			Expect(err).ShouldNot(HaveOccurred())

			res := make(map[string]sonarclient.ActiveRule, len(rules))
			for _, r := range rules {
				res[r.Key] = r
			}

			return res
		}

		updateRules := func(mutate func(rules map[string]sonarApi.Rule)) {
			Eventually(func() error {
				cr := &sonarApi.SonarQualityProfile{}
				if err := k8sClient.Get(ctx, namespacedName, cr); err != nil {
					return err
				}

				mutate(cr.Spec.Rules)

				return k8sClient.Update(ctx, cr)
			}, timeout, interval).Should(Succeed())
		}

		By("Creating a profile with a parent and an own rule")
		Expect(k8sClient.Create(ctx, &sonarApi.SonarQualityProfile{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: namespace},
			Spec: sonarApi.SonarQualityProfileSpec{
				Name:     profileName,
				Language: "java",
				Parent:   parentName,
				Rules:    map[string]sonarApi.Rule{ownRule: {Severity: "CRITICAL"}},
				SonarRef: common.SonarRef{Name: sonarName},
			},
		})).Should(Succeed())

		var inheritedRule sonarclient.ActiveRule

		Eventually(func(g Gomega) {
			cr := &sonarApi.SonarQualityProfile{}
			g.Expect(k8sClient.Get(ctx, namespacedName, cr)).Should(Succeed())
			g.Expect(cr.Status.Value).Should(Equal(common.StatusCreated))
			g.Expect(cr.Status.Error).Should(BeEmpty())

			profile, err := sc.GetQualityProfile(ctx, profileName, "java")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(profile.ParentName).Should(Equal(parentName))
		}, timeout, interval).Should(Succeed())

		By("Checking that the own rule is active and the parent rules are inherited")
		rules := activeRules()
		Expect(rules).Should(HaveKey(ownRule))
		Expect(rules[ownRule].Severity).Should(Equal("CRITICAL"))
		Expect(rules[ownRule].Inherit).Should(Equal(sonarclient.InheritanceNone))

		for _, r := range rules {
			if r.Inherit == sonarclient.InheritanceInherited {
				inheritedRule = r

				break
			}
		}

		Expect(inheritedRule.Key).ShouldNot(BeEmpty(), "profile has no inherited rules")

		By("Overriding an inherited rule")
		severity := "BLOCKER"
		if inheritedRule.Severity == severity {
			severity = "INFO"
		}

		updateRules(func(rules map[string]sonarApi.Rule) {
			rules[inheritedRule.Key] = sonarApi.Rule{Severity: severity}
		})
		Eventually(func() sonarclient.Inheritance {
			return activeRules()[inheritedRule.Key].Inherit
		}, timeout, interval).Should(Equal(sonarclient.InheritanceOverrides))
		Expect(activeRules()[inheritedRule.Key].Severity).Should(Equal(severity))

		By("Removing the override from the spec resets the rule to the parent")
		updateRules(func(rules map[string]sonarApi.Rule) {
			delete(rules, inheritedRule.Key)
		})
		Eventually(func() sonarclient.ActiveRule {
			return activeRules()[inheritedRule.Key]
		}, timeout, interval).Should(And(
			HaveField("Inherit", sonarclient.InheritanceInherited),
			HaveField("Severity", inheritedRule.Severity),
		))

		By("Removing the own rule from the spec deactivates it, inherited rules stay")
		updateRules(func(rules map[string]sonarApi.Rule) {
			delete(rules, ownRule)
		})
		Eventually(func() map[string]sonarclient.ActiveRule {
			return activeRules()
		}, timeout, interval).ShouldNot(HaveKey(ownRule))
		Expect(activeRules()).Should(HaveKey(inheritedRule.Key))

		By("Deleting the profile")
		cr := &sonarApi.SonarQualityProfile{}
		Expect(k8sClient.Get(ctx, namespacedName, cr)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, cr)).Should(Succeed())
		Eventually(func() bool {
			return k8sErrors.IsNotFound(k8sClient.Get(ctx, namespacedName, &sonarApi.SonarQualityProfile{}))
		}, timeout, interval).Should(BeTrue())
		Eventually(func() bool {
			_, err := sc.GetQualityProfile(ctx, profileName, "java")

			return sonarclient.IsErrNotFound(err)
		}, timeout, interval).Should(BeTrue())
	})
	It("Should report the missing parent in the child status after the parent profile is deleted", func() {
		const (
			parentCR    = "cascade-parent"
			childCR     = "cascade-child"
			parentName  = "cascade-parent"
			childName   = "cascade-child"
			recoverTime = time.Second * 60 // the failed child is requeued every 30s
		)

		sc := sonarclient.NewClient(sonarUrl, sonarUser, sonarPassword)
		parentKey := types.NamespacedName{Name: parentCR, Namespace: namespace}
		childKey := types.NamespacedName{Name: childCR, Namespace: namespace}

		newParent := func() *sonarApi.SonarQualityProfile {
			return &sonarApi.SonarQualityProfile{
				ObjectMeta: metav1.ObjectMeta{Name: parentCR, Namespace: namespace},
				Spec: sonarApi.SonarQualityProfileSpec{
					Name:     parentName,
					Language: "java",
					Parent:   "Sonar way",
					SonarRef: common.SonarRef{Name: sonarName},
				},
			}
		}

		childStatus := func() (sonarApi.SonarQualityProfileStatus, error) {
			cr := &sonarApi.SonarQualityProfile{}
			err := k8sClient.Get(ctx, childKey, cr)

			return cr.Status, err
		}

		By("Creating a parent and a child profile")
		Expect(k8sClient.Create(ctx, newParent())).Should(Succeed())
		Expect(k8sClient.Create(ctx, &sonarApi.SonarQualityProfile{
			ObjectMeta: metav1.ObjectMeta{Name: childCR, Namespace: namespace},
			Spec: sonarApi.SonarQualityProfileSpec{
				Name:     childName,
				Language: "java",
				Parent:   parentName,
				SonarRef: common.SonarRef{Name: sonarName},
			},
		})).Should(Succeed())

		Eventually(func(g Gomega) {
			status, err := childStatus()
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(status.Value).Should(Equal(common.StatusCreated))

			profile, err := sc.GetQualityProfile(ctx, childName, "java")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(profile.ParentName).Should(Equal(parentName))
		}, timeout, interval).Should(Succeed())

		By("Deleting the parent profile, SonarQube deletes the child profile with it")
		parent := &sonarApi.SonarQualityProfile{}
		Expect(k8sClient.Get(ctx, parentKey, parent)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, parent)).Should(Succeed())
		Eventually(func() bool {
			return k8sErrors.IsNotFound(k8sClient.Get(ctx, parentKey, &sonarApi.SonarQualityProfile{}))
		}, timeout, interval).Should(BeTrue())

		By("The child is reconciled and is not left healthy")
		Eventually(func(g Gomega) {
			status, err := childStatus()
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(status.Value).Should(Equal("error"))
			g.Expect(status.Error).Should(ContainSubstring("not found"))
		}, timeout, interval).Should(Succeed())

		By("Recreating the parent heals the child")
		Expect(k8sClient.Create(ctx, newParent())).Should(Succeed())
		Eventually(func(g Gomega) {
			status, err := childStatus()
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(status.Value).Should(Equal(common.StatusCreated))
			g.Expect(status.Error).Should(BeEmpty())

			profile, err := sc.GetQualityProfile(ctx, childName, "java")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(profile.ParentName).Should(Equal(parentName))
		}, recoverTime, interval).Should(Succeed())

		By("Cleaning up, the child first")
		for _, key := range []types.NamespacedName{childKey, parentKey} {
			cr := &sonarApi.SonarQualityProfile{}
			Expect(k8sClient.Get(ctx, key, cr)).Should(Succeed())
			Expect(k8sClient.Delete(ctx, cr)).Should(Succeed())
			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, key, &sonarApi.SonarQualityProfile{}))
			}, timeout, interval).Should(BeTrue())
		}
	})
})
