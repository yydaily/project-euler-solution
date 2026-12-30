#include <array>
#include <cstdlib>
#include <iostream>
#include <set>

long long triangle(long long n) {
    return n * (n + 1) / 2;
}

long long axes(long long limit) {
    long long total = 0;
    // Group R = q*(2*j+1) by its largest power-of-two divisor q.
    for (long long q = 1; q <= limit; q *= 2) {
        long long n = (limit / q - 1) / 2, h = (q - 1) / 2;
        long long linear = triangle(n);
        long long square = n * (n + 1) * (2 * n + 1) / 6;
        long long base = q * (2 * square + linear) + h * (2 * linear + n + 1);
        total += 4 * q * base - q * (square + linear);
        if (q > 1) total -= 2 * q * square;
    }
    return total;
}

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a % b;
        a = b;
        b = r;
    }
    return std::abs(a);
}

long long power(long long x, int e) {
    long long result = 1;
    for (int i = 0; i < e; i++) result *= x;
    return result;
}

std::array<long long, 2> complexPower(long long x, long long y, int e) {
    long long a = 1, b = 0;
    for (int i = 0; i < e; i++) {
        long long next = a * x - b * y;
        b = a * y + b * x;
        a = next;
    }
    return {a, b};
}

long long extra(int a, int b, long long limit) {
    std::set<std::array<long long, 3>> seen;
    for (long long u = 2; 2 * power(u * u + 1, a) <= limit; u++) {
        for (long long v = 1; v < u; v++) {
            long long c = u * u + v * v, den = power(c, a);
            if (2 * den > limit) break;
            if (c % 2 == 0 || gcd(u, v) != 1) continue;
            long long x = u * u - v * v, y = 2 * u * v;
            long long scale = a * power(c, a - b);
            // Four rotations and their conjugates cover all signs and orientations.
            for (int j = 0; j < 4; j++) {
                std::array<long long, 2> h = complexPower(x, y, b);
                std::array<long long, 2> k = complexPower(x, -y, a);
                long long real = scale * h[0] + b * k[0];
                long long imag = scale * h[1] + b * k[1];
                long long g = gcd(gcd(real, imag), den);
                seen.insert({real / g, imag / g, den / g});
                seen.insert({real / g, -imag / g, den / g});
                long long next = -y;
                y = x;
                x = next;
            }
        }
    }
    long long total = 0;
    for (const auto& p : seen) {
        long long count = limit / ((a + b) * p[2]);
        total += (std::abs(p[0]) + std::abs(p[1])) * triangle(count);
    }
    return total;
}

int main() {
    long long limit = 1000000, total = axes(limit);
    for (int a = 2; 2 * power(5, a) <= limit; a++)
        for (int b = 1; b < a; b++)
            if (gcd(a, b) == 1) total += extra(a, b, limit);
    std::cout << (total) << '\n';
}
