#include <algorithm>
#include <iostream>
#include <string>

int main() {
    // The largest possible minimum outer node is 6. Then every line sums to 14.
    // The first inner pair must be 5,3 in the larger of the two orientations.
    int inner[] = {5, 3, 1, 2, 4};
    std::string best;
    do {
        bool used[11]{};
        std::string ring;
        for (int i = 0; i < 5; ++i) {
            int a = inner[i], b = inner[(i + 1) % 5];
            int outer = 14 - a - b;
            if (outer < 6 || outer > 10 || used[outer])
                break;
            used[outer] = true;
            ring += std::to_string(outer) + std::to_string(a) + std::to_string(b);
        }
        if (ring.size() == 16)
            best = std::max(best, ring);
    } while (std::next_permutation(inner + 2, inner + 5));
    std::cout << best << '\n';
}
