#include <iostream>
#include <vector>
#include <unordered_set>

long long solve(int n) {
    const int mod = 1000000007;
    std::unordered_set<long long> products{1};

    std::vector<long long> row(11);
    for (int i = 0; i <= 10; ++i) {
        long long full = products.size(), odd = 0;
        for (long long x : products) odd += x%2;
        for (int j = 0; j <= 10-i; ++j)
            for (int k = 0; k <= 10-i-j; ++k)
                row[i+j+k] += (full+j*odd)*(j+1)*(k+1)*(k+2)*(k+3)/6;

        if (i == 10) break;
        std::unordered_set<long long> next;
        for (int y = 1; y <= 30; ++y) {
            int rest = y;
            for (int p : {2,3,5,7})
                while (rest%p == 0) rest /= p;
            if (rest == 1)
                for (long long x : products) next.insert(x*y);
        }
        products.swap(next);
    }

    // Newton expansion in binomial coefficients.
    std::vector<long long> inv(11);
    inv[1] = 1;
    long long total = row[0], choose = 1;
    for (int k = 1; k <= 10; ++k) {
        if (k > 1) inv[k] = mod - mod/k*inv[mod%k]%mod;
        choose = choose*(n-k+1)%mod*inv[k]%mod;
        for (int j = 0; j <= 10-k; ++j) row[j] = row[j+1]-row[j];
        total = (total + row[0]*choose)%mod;
    }
    return (total+mod)%mod;
}

int main() {
    std::cout << solve(10001) << '\n';
}
