#include <iostream>
#include <vector>
#include <algorithm>
#include <string>
#include <stdexcept>

std::string solve() {
    const int limit = 50000;
    const long long base = 100000000000LL;
    std::vector<long long> mask(1 << 11), tail(limit);
    std::vector<int> seen(limit), minLength(limit+1);
    for (int i = 1; i < (1 << 11); ++i)
        mask[i] = 10 * mask[i / 2] + i % 2;

    long long high = 0, low = 0;
    int stamp = 0, digitsN = 1, scale = 10;
    for (int n = 1; n <= limit; ++n) {
        if (n == scale) {
            ++digitsN;
            scale *= 10;
        }
        if (minLength[n] < 0) continue;
        for (int len = std::max(digitsN, minLength[n]); ; ++len) {
            if (len > 22) throw std::overflow_error("Increase digit bound");
            int k = len / 2, h = len - k;
            long long width = 9 * mask[(1 << k) - 1] + 1, shift = width % n;
            long long best = base, last = 0;
            for (int a = 0; a < 9; ++a) {
                if (a*mask[(1 << h)-1] > best) break;
                for (int b = a + 1; b <= 9; ++b) {
                    if (n % 2 == 0 && a % 2 != 0 && b % 2 != 0) continue;
                    if (n % 5 == 0 && a % 5 != 0 && b % 5 != 0) continue;
                    if (n % 10 == 0 && a != 0) continue;
                    ++stamp;
                    // Descending suffixes leave the least one for each residue.
                    for (int j = (1 << k) - 1; j >= 0; --j) {
                        long long y = a * mask[(1 << k) - 1] + (b - a) * mask[j];
                        int r = (int) (y % n);
                        seen[r] = stamp;
                        tail[r] = y;
                    }
                    int first = a == 0 ? 1 << (h - 1) : 0;
                    for (int i = first; i < (1 << h); ++i) {
                        long long x = a * mask[(1 << h) - 1] + (b - a) * mask[i];
                        if (x > best) break;
                        int r = (int) ((n - x * shift % n) % n);
                        if (seen[r] == stamp) {
                            if (x < best || tail[r] < last) {
                                best = x;
                                last = tail[r];
                            }
                            break;
                        }
                    }
                }
            }
            if (best < base) {
                long long divisor = base / width;
                // A divisible multiple shares this exact minimum. Mark it done.
                for (int m = n; m <= limit; m += n) {
                    if (minLength[m] < 0) continue;
                    if ((best*(width%m)+last)%m != 0) {
                        minLength[m] = std::max(minLength[m], len);
                        continue;
                    }
                    minLength[m] = -1;
                    low += (best % divisor) * width + last;
                    high += best / divisor + low / base;
                    low %= base;
                }
                break;
            }
        }
    }
    std::string digits = std::to_string(high) + std::to_string(base + low).substr(1);
    std::string s = std::to_string((std::stoll(digits.substr(0, 14)) + 5) / 10);
    return s.substr(0, 1) + "." + s.substr(1) + "e" + std::to_string(digits.size() - 1);
}

int main() {
    std::cout << solve() << '\n';
}
