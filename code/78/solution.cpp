#include <iostream>
#include <vector>

int main() {
    constexpr int mod = 1'000'000;
    std::vector<int> partitions{1}; // p(0) = 1
    std::vector<int> positive, negative;
    int k = 1, first = 1, second = 2;
    for (int n = 1;; ++n) {
        // Activate each offset once, as soon as p(n - offset) is defined.
        if (n == first || n == second) {
            (k % 2 ? positive : negative).push_back(n);
            if (n == second) {
                ++k;
                first = k * (3 * k - 1) / 2;
                second = first + k;
            }
        }

        long long total = 0;
        for (int offset : positive)
            total += partitions[n - offset];
        for (int offset : negative)
            total -= partitions[n - offset];
        int residue = total % mod;
        if (residue == 0) {
            std::cout << n << '\n';
            return 0;
        }
        partitions.push_back(residue < 0 ? residue + mod : residue);
    }
}
