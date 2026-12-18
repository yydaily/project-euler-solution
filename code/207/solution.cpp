#include <algorithm>
#include <iostream>

int main() {
    // Exactly p perfect partitions for 2^p - 1 <= count <= 2^(p+1) - 2.
    for (int p = 1; ; ++p) {
        long long count = std::max((1LL << p) - 1, 12345LL * p + 1);
        if (count <= (1LL << (p + 1)) - 2) {
            std::cout << count * (count + 1) << '\n';
            return 0;
        }
    }
}
