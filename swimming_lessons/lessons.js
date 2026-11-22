class Lesson {
  constructor({ level, minAge, maxAge, capacity }) {
    this.level = level;
    this.minAge = minAge;
    this.maxAge = maxAge;
    this.capacity = capacity;
    this.children = [];
  }

  enrol(child) {
    if (child.age < this.minAge || child.age > this.maxAge) {
      throw new Error(`${child.name} is not in the age range for ${this.level}`);
    }
    if (this.children.some((enrolled) => enrolled.name === child.name)) {
      throw new Error(`${child.name} is already enrolled in ${this.level}`);
    }
    if (this.children.length >= this.capacity) {
      throw new Error(`${this.level} is full`);
    }
    this.children.push(child);
  }

  get spacesLeft() {
    return this.capacity - this.children.length;
  }
}

module.exports = { Lesson };
