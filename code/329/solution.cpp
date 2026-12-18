#include <iostream>
#include <vector>
#include <string>

using namespace std;
using i64 = long long;

i64 divisor(i64 a, i64 b) {
    while (b > 0) {
        i64 r = a % b;
        a = b;
        b = r;
    }
    return a;
}

string probability(int size, const string& calls) {
    vector<bool> composite(size + 1);
    composite[1] = true;
    for (int p = 2; p * p <= size; ++p) {
        if (composite[p]) continue;
        for (int i = p * p; i <= size; i += p) composite[i] = true;
    }
    vector<i64> weights(size + 1);
    for (int i = 1; i <= size; ++i) weights[i] = 1;
    i64 denominator = size;
    for (int step = 0; step < (int) calls.size(); ++step) {
        if (step > 0) {
            vector<i64> moved(size + 1);
            for (int i = 1; i <= size; ++i) {
                moved[i > 1 ? i - 1 : 2] += weights[i];
                moved[i < size ? i + 1 : size - 1] += weights[i];
            }
            weights.swap(moved);
            denominator *= 2;
        }
        for (int i = 1; i <= size; ++i) {
            if (!composite[i] == (calls[step] == 'P')) weights[i] *= 2;
        }
        denominator *= 3;
    }
    i64 numerator = 0;
    for (i64 weight : weights) numerator += weight;
    i64 g = divisor(numerator, denominator);
    return to_string(numerator / g) + "/" + to_string(denominator / g);
}

int main() {
    cout << probability(500, "PPPPNNPPPNPPNPN") << '\n';
}
