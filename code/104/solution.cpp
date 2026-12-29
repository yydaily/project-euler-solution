#include <iostream>
#include <stdexcept>

bool pandigital(int n) {
    int mask = 0;
    while (n) {
        int bit = 1 << (n % 10);
        if (mask & bit)
            return false;
        mask |= bit;
        n /= 10;
    }
    return mask == 0x3fe;
}

struct Bounds {
    long long lo, hi;

    void scale_down() {
        lo /= 10;
        hi = (hi + 9) / 10;
    }

    int leading() const {
        long long a = lo, b = hi;
        while (b >= 1'000'000'000) {
            a /= 10;
            b /= 10;
        }
        if (a != b)
            throw std::runtime_error("Ambiguous leading digits");
        return static_cast<int>(a);
    }
};

int main() {
    int prev = 1, tail = 1;
    Bounds a{1, 1}, b{1, 1};
    for (int n = 3;; ++n) {
        int next = (prev + tail) % 1'000'000'000;
        prev = tail;
        tail = next;
        Bounds sum{a.lo + b.lo, a.hi + b.hi};
        a = b;
        b = sum;
        // Keep both consecutive terms on the same decimal scale.
        if (b.hi >= 1'000'000'000'000'000'000LL) {
            a.scale_down();
            b.scale_down();
        }
        if (tail % 9 == 0 && pandigital(tail) && pandigital(b.leading())) {
            std::cout << n << '\n';
            return 0;
        }
    }
}
