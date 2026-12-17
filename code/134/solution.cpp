#include <iostream>
#include <vector>

// Extended Euclidean algorithm for coprime a and m.
long long inverse(long long a, long long m) {
    long long b = m, x = 1, y = 0;
    while (b != 0) {
        long long q = a / b;
        long long r = a - q * b, next = x - q * y;
        a = b;
        b = r;
        x = y;
        y = next;
    }
    return (x % m + m) % m;
}

int main() {
    constexpr int last = 1000003; // First prime above one million.
    std::vector<bool> composite(last + 1);
    for (int p = 2; p * p <= last; ++p)
        if (!composite[p])
            for (int n = p * p; n <= last; n += p)
                composite[n] = true;

    int p1 = 5;
    long long total = 0, scale = 10;
    for (int p2 = 7; p2 <= last; ++p2) {
        if (composite[p2])
            continue;
        while (scale <= p1)
            scale *= 10;
        long long prefix = (p2 - p1) * inverse(scale, p2) % p2;
        total += prefix * scale + p1;
        p1 = p2;
    }
    std::cout << total << '\n';
}
