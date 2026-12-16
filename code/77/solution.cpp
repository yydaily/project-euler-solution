#include <iostream>
#include <vector>

int main() {
    for (int limit = 16;; limit *= 2) {
        std::vector<bool> composite(limit + 1);
        std::vector<long long> ways(limit + 1);
        ways[0] = 1;
        for (int p = 2; p <= limit; ++p) {
            if (composite[p])
                continue;
            for (int m = p * p; m <= limit; m += p)
                composite[m] = true;
            for (int sum = p; sum <= limit; ++sum)
                ways[sum] += ways[sum - p];
        }

        for (int n = 2; n <= limit; ++n) {
            if (ways[n] > 5000) {
                std::cout << n << '\n';
                return 0;
            }
        }
    }
}
