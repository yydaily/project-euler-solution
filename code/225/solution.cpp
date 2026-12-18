#include <algorithm>
#include <iostream>
#include <vector>

bool avoidsZero(int n) {
    int a = 1, b = 1, c = 1;
    do {
        int next = (a + b + c) % n;
        if (next == 0) return false;
        a = b;
        b = c;
        c = next;
    } while (a != b || b != c);
    // Equal residues restart the same sequence scaled by a unit modulo n.
    return true;
}

int main() {
    std::vector<int> bases;
    int remaining = 124;
    for (int n = 3; ; n += 2) {
        if (std::none_of(bases.begin(), bases.end(), [n](int d) { return n % d == 0; })) {
            if (!avoidsZero(n)) continue;
            bases.push_back(n);
        }
        if (--remaining == 0) {
            std::cout << n << '\n';
            return 0;
        }
    }
}
