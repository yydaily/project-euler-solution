#include <iostream>
#include <vector>
#include <cmath>
#include <stdexcept>

// Four-decimal-place chunks used when the floating-point sign is uncertain.
const int R[] = {14655, 7123, 1876, 7680, 2665, 6731, 2252, 1993, 9108, 255, 7756, 8472};
const int R2[] = {21478, 9903, 5704, 7873, 5402, 6214, 9649, 3098, 7364, 9167, 6615, 370};

bool nonnegative(long long a, long long b, long long c) {
    if (b == 0 && c == 0) return a >= 0;
    double approx = a+1.465571231876768*b+2.1478990357047874*c;
    long long bound = std::abs(b)+std::abs(c);
    if (std::abs(approx) > 1e-14*(std::abs(a)+bound)) return approx > 0;
    long long v = a;
    for (int i = 0; i < 12; ++i) {
        v = 10000*v+R[i]*b+R2[i]*c;
        if (v > bound || v < -bound) return v > 0;
    }
    throw std::logic_error("insufficient precision");
}

long long solve(long long n) {
    long long x[100], y[100], z[100];
    x[0] = 1;
    y[0] = z[0] = 0;
    int size = 0;
    while (nonnegative(n*n-x[size], -y[size], -z[size])) {
        x[size+1] = z[size];
        y[size+1] = x[size];
        z[size+1] = y[size]+z[size];
        ++size;
    }
    long long total = 0;
    for (long long j = 1; j <= n; j++) {
        long long a = j*j, b = 0, c = 0;
        int i = size-1;
        while (i >= 0) {
            if (nonnegative(a-x[i], b-y[i], c-z[i])) {
                a -= x[i];
                b -= y[i];
                c -= z[i];
                ++total;
                i -= 3;
            } else --i;
        }
        // Shift the exact remainder, counting fractional digits until zero.
        while (a != 0 || b != 0 || c != 0) {
            long long next = b+c;
            b = a;
            a = c;
            c = next;
            if (++i >= 0 && nonnegative(a-1, b, c)) {
                --a;
                ++total;
                i = -3;
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(5000000) << '\n';
}
