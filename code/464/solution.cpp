#include <iostream>
#include <vector>

int step(int mu, int sign) {
    return mu == 0 ? 0 : (mu == sign ? 100 : -99);
}

long long inversions(const std::vector<signed char>& mu, int sign) {
    int low = 0, high = 0, sum = 0;
    for (signed char x : mu) {
        sum += step(x, sign);
        if (sum < low) low = sum;
        if (sum > high) high = sum;
    }
    // Index larger prefix values first so we query strictly larger values.
    std::vector<int> tree(high-low+2);
    long long count = 0;
    sum = 0;
    for (signed char x : mu) {
        sum += step(x, sign);
        int index = high-sum+1;
        for (int i = index-1; i > 0; i -= i & -i) count += tree[i];
        for (int i = index; i < (int)tree.size(); i += i & -i) tree[i]++;
    }
    return count;
}

long long solve(int n) {
    std::vector<signed char> mu(n+1);
    std::vector<bool> composite(n+1);
    for (int i = 1; i <= n; i++) mu[i] = 1;
    for (int p = 2; p <= n; p++) {
        if (composite[p]) continue;
        for (int j = p; j <= n; j += p) {
            mu[j] *= -1;
            if (j > p) composite[j] = true;
        }
        if (p <= n/p)
            for (int j = p*p; j <= n; j += p*p) mu[j] = 0;
    }
    return (long long)n*(n+1)/2-inversions(mu, 1)-inversions(mu, -1);
}

int main() {
    std::cout << solve(20000000) << '\n';
}
