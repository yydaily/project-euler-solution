#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

long long solve(int n) {
    int limit = n/2, root = (int)std::sqrt(n);
    std::vector<bool> composite(root+1);
    for (int p = 2; p*p <= root; ++p)
        if (!composite[p])
            for (int j = p*p; j <= root; j += p) composite[j] = true;

    int size = std::max(8192, root);
    std::vector<long long> weight(size);
    std::vector<int> rest(size);
    long long odd = (n+1)/2, total = -odd*odd;
    for (int start = 1; start <= limit; start += size) {
        int length = std::min(size, limit+1-start);
        for (int k = 0; k < length; ++k) weight[k] = rest[k] = 2*(start+k);
        for (int p = 2; p <= root; ++p) {
            if (composite[p]) continue;
            int step = p == 2 ? 1 : p;
            for (int k = (step-start%step)%step; k < length; k += step) {
                long long value = weight[k]-weight[k]/p;
                int x = rest[k]/p;
                // Each pair of copies of p contributes one p to the root.
                while (x%p == 0) {
                    value *= p;
                    x /= p;
                    if (x%p != 0) break;
                    x /= p;
                }
                weight[k] = value;
                rest[k] = x;
            }
        }
        for (int k = 0; k < length; ++k) {
            long long value = weight[k];
            if (rest[k] > 1) value -= value/rest[k];
            long long count = limit/(start+k);
            total += value*(count*(count+1)/2);
        }
    }
    return total;
}

int main() {
    std::cout << solve(12345678) << '\n';
}
