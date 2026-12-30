#include <iostream>
#include <cstdint>

// For f(j) = floor(a*j/q), sum 3*f(j), 3*j*f(j) and 3*f(j)*(f(j)+1)/2.
// Keep only the low 64 bits until the final inversion count is formed.
using Word = std::uint64_t;
struct Sums {
    Word x, y, z;
};

Sums floorSums(Word a, Word q, Word n) {
    if (n == 0) return {0, 0, 0};
    Word t = a/q, b = a%q, h = b*n/q;
    Word tri = n*(n+1)/2;
    Sums s = floorSums(q, b, h);
    Word x = 3*n*h-s.x;
    Word y = 3*tri*h-s.z;
    Word z = 3*n*(h*(h+1)/2)-s.y;
    return {x+3*t*tri, y+t*tri*(2*n+1),
            z+t*y+t*t*tri*(n-1)+3*(t*(t+1)/2)*tri};
}

long long inversions(long long step, long long q, long long length) {
    Sums s = floorSums(step, q, length);
    return (3*s.y-(2*length+1)*s.x)/3;
}

// Lift the inverse of an odd number one binary digit at a time.
long long inverse(long long n, long long q) {
    long long x = 1;
    for (long long bit = 2; bit < q; bit *= 2)
        if ((n*x & bit) != 0) x += bit;
    return x;
}

long long solve(long long n) {
    long long triangles = n*(3*n+1)/2, total = 0, q = 1;
    while (q < n) {
        long long pairs = (q-1)*(q-2)/2;
        total += triangles-2*pairs+inversions(n%q, q, q-1);
        q *= 2;
    }
    // The last incomplete scale has n < q < 2n.
    long long length = 2*n-q+1;
    long long inv = length-1+inversions(inverse(n, q), q, length-1);
    return total+2*length+length*(length-1)/2+inv;
}

int main() {
    std::cout << solve(123456789) << '\n';
}
