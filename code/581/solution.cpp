#include <iostream>
#include <vector>
#include <cmath>
#include <stdexcept>

const int primes[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47};
// https://11011110.github.io/blog/2007/03/23/smooth-pairs.html
const long long BOUND = 1109496723125L;

bool smooth(long long n) {
    for (int p : primes)
        while (n%p == 0) n /= p;
    return n == 1;
}

long long solve() {
    std::vector<long long> products(1 << 15);
    products[0] = 1;
    int size = 1;
    for (int p : primes) {
        for (int j = 0; j < size; ++j) products[j+size] = products[j]*p;
        size *= 2;
    }
    long long total = 0;
    int count = 0;
    for (int j = 1; j < size; ++j) {
        long long d = products[j], root = (long long)std::sqrt(d);
        while (root*root > d) --root;
        while ((root+1)*(root+1) <= d) ++root;
        long long a = root, m = 0, den = 1, prev = 0, x = 1;
        bool positive = false;
        while (a <= (2*BOUND+1-prev)/x) {
            long long next = a*x + prev;
            prev = x;
            x = next;
            m = den*a - m;
            den = (d - m*m)/den;
            if (positive && den == 1 && x%2 == 1) {
                long long n = x/2;
                if (smooth(n) && smooth(n+1)) {
                    total += n;
                    ++count;
                }
            }
            positive = !positive;
            a = (root + m)/den;
        }
    }
    if (count != 1502) throw std::runtime_error("incomplete enumeration");
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
