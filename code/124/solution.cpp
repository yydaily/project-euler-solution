#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 100000;
    std::vector<int> rad(limit + 1, 1);
    for (int p = 2; p <= limit; ++p) {
        if (rad[p] == 1)
            for (int n = p; n <= limit; n += p)
                rad[n] *= p;
    }

    std::vector<int> count(limit + 1);
    for (int n = 1; n <= limit; ++n)
        ++count[rad[n]];

    // Skip whole groups, then resolve ties in increasing order of n.
    int rank = 10000, value = 1;
    while (rank > count[value])
        rank -= count[value++];
    for (int n = 1; n <= limit; ++n) {
        if (rad[n] == value && --rank == 0) {
            std::cout << n << '\n';
            break;
        }
    }
}
