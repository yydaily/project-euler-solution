#include <iostream>
#include <vector>

int main() {
    constexpr int mod = 1'000'000;
    std::vector<int> partitions{1}; // p(0) = 1
    for (int n = 1;; ++n) {
        long long total = 0;
        for (int k = 1;; ++k) {
            int first = k * (3 * k - 1) / 2;
            if (first > n)
                break;
            // The two offsets for k have the same sign.
            int pair = partitions[n - first];
            if (first + k <= n)
                pair += partitions[n - first - k];
            total += k % 2 ? pair : -pair;
        }
        int residue = total % mod;
        if (residue == 0) {
            std::cout << n << '\n';
            return 0;
        }
        partitions.push_back(residue < 0 ? residue + mod : residue);
    }
}
