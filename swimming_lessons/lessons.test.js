const { Lesson } = require('./lessons');

describe('Lesson', () => {
  test('enrols a child in the age range', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    const ava = { name: 'Ava', age: 6 };
    lesson.enrol(ava);
    expect(lesson.children).toEqual([ava]);
  });

  test('accepts children at both ends of the age range', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    const ava = { name: 'Ava', age: 5 };
    const ben = { name: 'Ben', age: 7 };
    lesson.enrol(ava);
    lesson.enrol(ben);
    expect(lesson.children).toEqual([ava, ben]);
  });

  test('turns away a child who is too young', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    expect(() => lesson.enrol({ name: 'Cai', age: 4 })).toThrow('Cai is not in the age range for Stage 2');
  });

  test('turns away a child who is too old', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    expect(() => lesson.enrol({ name: 'Cai', age: 8 })).toThrow('Cai is not in the age range for Stage 2');
  });

  test('turns away a child who is already enrolled', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    lesson.enrol({ name: 'Ava', age: 6 });
    expect(() => lesson.enrol({ name: 'Ava', age: 6 })).toThrow('Ava is already enrolled in Stage 2');
  });

  test('turns away a child when the lesson is full', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    lesson.enrol({ name: 'Ava', age: 6 });
    lesson.enrol({ name: 'Ben', age: 6 });
    lesson.enrol({ name: 'Cai', age: 6 });
    expect(() => lesson.enrol({ name: 'Dan', age: 6 })).toThrow('Stage 2 is full');
  });

  test('counts the spaces left', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    lesson.enrol({ name: 'Ava', age: 6 });
    lesson.enrol({ name: 'Ben', age: 6 });
    expect(lesson.spacesLeft).toBe(1);
  });

  test('has no spaces left when full', () => {
    const lesson = new Lesson({ level: 'Stage 2', minAge: 5, maxAge: 7, capacity: 3 });
    lesson.enrol({ name: 'Ava', age: 6 });
    lesson.enrol({ name: 'Ben', age: 6 });
    lesson.enrol({ name: 'Cai', age: 6 });
    expect(lesson.spacesLeft).toBe(0);
  });
});
