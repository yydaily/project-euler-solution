#include <array>
#include <iomanip>
#include <iostream>
#include <vector>

constexpr long long mod = 100000000;
constexpr int colours = 1984;

// Left endpoints, right endpoints, upper inner, lower inner, centre.
long long extensions(bool bottomEdge) {
    std::array<std::vector<int>, 7> neighbours{{{}, {0}, {0}, {2}, {0, 2}, {1, 3}, {4, 5}}};
    if (bottomEdge) neighbours[3].push_back(1);
    int assigned[7] = {0, 1};
    auto visit = [&](auto&& self, int i, int used) -> long long {
        if (i == 7) return 1;
        int blocked = 0;
        for (int j : neighbours[i]) blocked |= 1 << assigned[j];
        long long total = 0;
        for (int c = 0; c < used; ++c) {
            if (blocked & (1 << c)) continue;
            assigned[i] = c;
            total += self(self, i + 1, used);
        }
        // Unused colours are interchangeable until first chosen.
        if (used < colours) {
            assigned[i] = used;
            total += (colours - used) * self(self, i + 1, used + 1);
        }
        return total % mod;
    };
    return visit(visit, 2, 2);
}

int main() {
    constexpr int a = 25, b = 75;
    // Pascal's rule avoids division modulo a composite number.
    long long choose[a + 1] = {1};
    for (int i = 1; i <= a + b; ++i) {
        for (int j = a; j > 0; --j) choose[j] = (choose[j] + choose[j - 1]) % mod;
    }
    long long total = choose[a] * colours * (colours - 1) % mod;
    long long waysA = extensions(true), waysB = extensions(false);
    for (int i = 0; i < a; ++i) total = total * waysA % mod;
    for (int i = 0; i < b; ++i) total = total * waysB % mod;
    std::cout << std::setfill('0') << std::setw(8) << total << '\n';
}
