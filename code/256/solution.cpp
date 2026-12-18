#include <iostream>

int best = 100000001;
int primes[10000];
int count = 0;

bool possible(int a, int b) {
    if (a <= 2) return true;
    int slack = 1 - a % 2;
    int blocks = (b + slack) / (a - 1);
    return b <= blocks * (a + 1) + slack;
}

int freeRooms(int size) {
    int rooms = 0;
    for (int a = 3; a * a <= size; ++a) {
        if (size % a == 0 && !possible(a, size / a)) ++rooms;
    }
    return rooms;
}

void search(int start, int size, int tau) {
    if (tau >= 399 && freeRooms(size) == 200) {
        best = size;
        return;
    }
    // Each extra prime factor can at most double the divisor count.
    for (int i = start; i < count; ++i) {
        int p = primes[i];
        long long lower = (long long) size * p;
        for (int t = 2 * tau; t < 399 && lower < best; t *= 2) lower *= p;
        if (lower >= best) break;
        long long value = (long long) size * p;
        for (int e = 1; value < best; ++e, value *= p) {
            search(i + 1, (int) value, tau * (e + 1));
        }
        if (start == 0) break;  // Only even areas.
    }
}

int main() {
    for (int p = 2; p <= 10000; ++p) {
        bool prime = true;
        for (int q = 2; q * q <= p; ++q) {
            if (p % q == 0) {
                prime = false;
                break;
            }
        }
        if (prime) primes[count++] = p;
    }
    search(0, 1, 1);
    std::cout << best << '\n';
}
