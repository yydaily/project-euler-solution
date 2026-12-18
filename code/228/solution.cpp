#include <iostream>
#include <numeric>
#include <vector>

int sides(int first, int last) {
    std::vector<int> phi(last + 1);
    std::iota(phi.begin(), phi.end(), 0);
    for (int p = 2; p <= last; ++p) {
        if (phi[p] != p) continue;
        for (int j = p; j <= last; j += p) phi[j] -= phi[j] / p;
    }
    int total = 0;
    for (int d = 1; d <= last; ++d) {
        // A reduced denominator contributes once if it divides some polygon size.
        if (last / d > (first - 1) / d) total += phi[d];
    }
    return total;
}

int main() {
    std::cout << sides(1864, 1909) << '\n';
}
