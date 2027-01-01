#include <iostream>
#include <numeric>
#include <vector>
using Int = long long;

bool match(const Int masks[], int i, int size, Int used) {
    if (i == size) return true;
    Int free = masks[i] & ~used;
    while (free != 0) {
        Int bit = free & -free;
        if (match(masks, i+1, size, used | bit)) return true;
        free -= bit;
    }
    return false;
}

Int solve() {
    Int options[37][36] = {}, group[36][37] = {};
    for (int d = 1; d <= 36; ++d)
        for (int r = 0; r < 36; ++r)
            for (int j = 0; j < 36; ++j) {
                if (r < d && (r+j) % d == 0) options[d][r] |= 1LL << j;
                if (std::gcd(r+j,36) == std::gcd(d,36)) group[r][d] |= 1LL << j;
            }

    std::vector<Int> starts;
    for (Int a = 1; a <= 36; ++a) starts.push_back(a);
    int factors[] = {8,3,5,7,11,13,17,5,19,23,29,31};
    Int modulus = 36;
    for (int factor : factors) {
        int divisors[36], size = 0;
        for (int d = 36; d > 0; --d)
            if (modulus*factor % d == 0 && 36 % d != 0) divisors[size++] = d;
        std::vector<Int> accepted;
        Int masks[36];
        // Increasing shifts preserve the order of the representatives.
        for (int shift = 0; shift < factor; ++shift) {
            for (Int base : starts) {
                Int a = base + shift*modulus;
                int r = (int)(base % 36);
                int i = 0;
                for (; i < size; ++i) {
                    int d = divisors[i];
                    masks[i] = options[d][(int)(a % d)] & group[r][d];
                    if (masks[i] == 0) break;
                }
                if (i == size && match(masks, 0, size, 0)) {
                    accepted.push_back(a);
                    if (size == 27 && accepted.size() == 36) return a;
                }
            }
        }
        starts.swap(accepted);
        modulus *= factor;
    }
    return starts[35];
}

int main() {
    std::cout << solve() << '\n';
}
